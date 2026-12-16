package rpcgw

import (
	"bytes"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.yorun.ai/vine/internal/core/mtls/mtlstest"
	"go.yorun.ai/vine/internal/daemon"
	"go.yorun.ai/vine/internal/daemon/hub/api/watched"
	"go.yorun.ai/vine/util/vcode"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

func endpointValue(instance string, endpoint string) string {
	return vcode.MustMarshalJsonS(watched.RpcServiceRegistration{
		Endpoint:      endpoint,
		ServiceName:   "demo.UserService",
		AppName:       "demo.app",
		AppInstanceId: instance,
	})
}

func newH2Backend(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	server := httptest.NewUnstartedServer(handler)
	server.Config.Protocols = new(http.Protocols)
	server.Config.Protocols.SetHTTP1(true)
	server.Config.Protocols.SetUnencryptedHTTP2(true)
	server.Start()
	t.Cleanup(server.Close)
	return server
}

func invokeForIsolationTest(t *testing.T, gateway *RpcGateway) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "http://demo.local/invoke/demo.UserService/Get", strings.NewReader(`{}`))
	setTestAuthHeaders(request)
	recorder := httptest.NewRecorder()
	gateway.Serve(testContext(recorder, request))
	return recorder
}

func TestRpcGatewaySkipsRefusedEndpointWithoutRetryingCurrentRequest(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	deadEndpoint := "http://" + listener.Addr().String()
	require.NoError(t, listener.Close())
	var calls atomic.Int32
	backend := newH2Backend(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusAccepted)
	}))
	target := newTestRpcGateway(t, map[string]string{
		watched.FormatRpcServiceRegistrationKey("demo.UserService", "demo.app", "dead"): endpointValue("dead", deadEndpoint),
		watched.FormatRpcServiceRegistrationKey("demo.UserService", "demo.app", "live"): endpointValue("live", backend.URL),
	})
	t.Cleanup(target.Stop)
	statuses := map[int]int{}
	for range 3 {
		statuses[invokeForIsolationTest(t, target).Code]++
	}
	require.Equal(t, map[int]int{http.StatusServiceUnavailable: 1, http.StatusAccepted: 2}, statuses)
	require.Equal(t, int32(2), calls.Load(), "a failed request must not be replayed against the healthy endpoint")
}

func TestRpcGatewayCountsTruncatedResponsesWithoutReexecutingRequests(t *testing.T) {
	var executions atomic.Int32
	backend := newH2Backend(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		executions.Add(1)
		// The application executed the request, but the response was truncated.
		w.Header().Set("Content-Length", "100")
		_, _ = w.Write([]byte("{"))
	}))
	target := newTestRpcGateway(t, map[string]string{
		watched.FormatRpcServiceRegistrationKey("demo.UserService", "demo.app", "broken"): endpointValue("broken", backend.URL),
	})
	t.Cleanup(target.Stop)
	for range 3 {
		response := invokeForIsolationTest(t, target)
		require.Equal(t, http.StatusServiceUnavailable, response.Code)
		require.Contains(t, response.Body.String(), "response body cannot be read")
	}
	response := invokeForIsolationTest(t, target)
	require.Equal(t, http.StatusServiceUnavailable, response.Code)
	require.Contains(t, response.Body.String(), "endpoint is unavailable")
	require.Equal(t, int32(3), executions.Load())
}

type h2GoAwayTestServer struct {
	endpoint string
	conns    atomic.Int32
	mutex    sync.Mutex
	bodies   []string
}

func (s *h2GoAwayTestServer) recordBody(body string) {
	s.mutex.Lock()
	s.bodies = append(s.bodies, body)
	s.mutex.Unlock()
}

func (s *h2GoAwayTestServer) receivedBodies() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	bodies := make([]string, len(s.bodies))
	copy(bodies, s.bodies)
	return bodies
}

func newH2GoAwayTestServer(t *testing.T, tlsConfig *tls.Config) *h2GoAwayTestServer {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	scheme := "http"
	if tlsConfig != nil {
		listener = tls.NewListener(listener, tlsConfig)
		scheme = "https"
	}
	server := new(h2GoAwayTestServer{endpoint: scheme + "://" + listener.Addr().String()})
	var wait sync.WaitGroup
	wait.Add(1)
	go func() {
		defer wait.Done()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			attempt := server.conns.Add(1)
			wait.Add(1)
			go func(conn net.Conn, attempt int32) {
				defer wait.Done()
				defer conn.Close()
				_ = serveH2GoAwayRequest(conn, attempt == 1, server.recordBody)
			}(conn, attempt)
		}
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		wait.Wait()
	})
	return server
}

func serveH2GoAwayRequest(conn net.Conn, goAway bool, record func(string)) error {
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	preface := make([]byte, len(http2.ClientPreface))
	if _, err := io.ReadFull(conn, preface); err != nil {
		return err
	}
	framer := http2.NewFramer(conn, conn)
	if err := framer.WriteSettings(); err != nil {
		return err
	}

	var body bytes.Buffer
	var streamID uint32
requestLoop:
	for {
		frame, err := framer.ReadFrame()
		if err != nil {
			return err
		}
		switch frame := frame.(type) {
		case *http2.SettingsFrame:
			if !frame.IsAck() {
				if err := framer.WriteSettingsAck(); err != nil {
					return err
				}
			}
		case *http2.PingFrame:
			if !frame.IsAck() {
				if err := framer.WritePing(true, frame.Data); err != nil {
					return err
				}
			}
		case *http2.HeadersFrame:
			streamID = frame.StreamID
			if frame.StreamEnded() {
				break requestLoop
			}
		case *http2.DataFrame:
			if frame.StreamID != streamID {
				continue
			}
			_, _ = body.Write(frame.Data())
			if frame.StreamEnded() {
				break requestLoop
			}
		}
	}

	record(body.String())
	if goAway {
		if err := framer.WriteGoAway(0, http2.ErrCodeNo, []byte("retry")); err != nil {
			return err
		}
		return nil
	}

	var responseHeaders bytes.Buffer
	encoder := hpack.NewEncoder(&responseHeaders)
	if err := encoder.WriteField(hpack.HeaderField{Name: ":status", Value: "200"}); err != nil {
		return err
	}
	if err := framer.WriteHeaders(http2.HeadersFrameParam{
		StreamID:      streamID,
		BlockFragment: responseHeaders.Bytes(),
		EndHeaders:    true,
	}); err != nil {
		return err
	}
	if err := framer.WriteData(streamID, true, []byte("retried")); err != nil {
		return err
	}
	return nil
}

func TestRpcGatewayRetriesH2RequestAfterUnprocessedGoAway(t *testing.T) {
	t.Run("h2c", func(t *testing.T) {
		server := newH2GoAwayTestServer(t, nil)
		target := newTestRpcGateway(t, map[string]string{
			watched.FormatRpcServiceRegistrationKey("demo.UserService", "demo.app", "instance-1"): endpointValue("instance-1", server.endpoint),
		})
		t.Cleanup(target.Stop)
		assertRpcGatewayH2Retry(t, target, server)
	})
	t.Run("mtls h2", func(t *testing.T) {
		ca := mtlstest.NewCA(t)
		serverIdentity := ca.Identity(t, daemon.LinkIdentity.SPIFFEPath())
		tlsConfig := serverIdentity.ServerConfig(daemon.PortalIdentity.SPIFFEPath())
		tlsConfig.NextProtos = []string{"h2"}
		server := newH2GoAwayTestServer(t, tlsConfig)
		target := newTestRpcGateway(t, map[string]string{
			watched.FormatRpcServiceRegistrationKey("demo.UserService", "demo.app", "instance-1"): vcode.MustMarshalJsonS(watched.RpcServiceRegistration{
				Endpoint:       server.endpoint,
				ServerIdentity: daemon.LinkIdentity,
				ServiceName:    "demo.UserService",
				AppName:        "demo.app",
				AppInstanceId:  "instance-1",
			}),
		})
		target.access.Identity = ca.Identity(t, daemon.PortalIdentity.SPIFFEPath())
		t.Cleanup(target.Stop)
		assertRpcGatewayH2Retry(t, target, server)
	})
}

func assertRpcGatewayH2Retry(t *testing.T, target *RpcGateway, server *h2GoAwayTestServer) {
	t.Helper()
	const requestBody = `{"value":"payload"}`
	request := httptest.NewRequest(http.MethodPost, "http://demo.local/invoke/demo.UserService/Get", strings.NewReader(requestBody))
	setTestAuthHeaders(request)
	recorder := httptest.NewRecorder()
	target.Serve(testContext(recorder, request))
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.Equal(t, "retried", recorder.Body.String())
	require.Equal(t, int32(2), server.conns.Load())
	require.Equal(t, []string{requestBody, requestBody}, server.receivedBodies())
}
