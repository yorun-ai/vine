package gwutil

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"

	"go.yorun.ai/vine/internal/core/link/ingressinproc"
	"go.yorun.ai/vine/internal/core/logger"
	rpchttp "go.yorun.ai/vine/internal/core/rpc/transport/http"
	rpcinproc "go.yorun.ai/vine/internal/core/rpc/transport/inproc"
	webinproc "go.yorun.ai/vine/internal/core/web/inproc"
	"go.yorun.ai/vine/internal/util/httputil"
)

type DoFunc func(req *http.Request) (*http.Response, error)

var httpClient = httputil.NewH2CClient()

// do is replaceable by same-package tests.
var do = func(req *http.Request) (*http.Response, error) {
	return httpClient.Do(req)
}

// ForwardRequest forwards portal requests to Vine endpoints. HTTP endpoints are
// expected to support h2c; inproc endpoints are dispatched directly.
func ForwardRequest(r *http.Request, endpoint string) (*http.Response, error) {
	return ForwardRequestWithTransport(r, endpoint, nil)
}

func ForwardRequestWithTransport(r *http.Request, endpoint string, transport http.RoundTripper) (*http.Response, error) {
	return forwardRequestWithTransport(r, endpoint, transport, false)
}

// ForwardWebRequestWithTransport forwards a web gateway request while preserving
// the incoming Host header for HTTP backends.
func ForwardWebRequestWithTransport(r *http.Request, endpoint string, transport http.RoundTripper) (*http.Response, error) {
	return forwardRequestWithTransport(r, endpoint, transport, true)
}

func forwardRequestWithTransport(r *http.Request, endpoint string, transport http.RoundTripper, preserveHost bool) (*http.Response, error) {
	ctx, cancel := httputil.ContextWithForwardTimeout(r)

	var response *http.Response
	var err error
	if ingressinproc.IsEndpoint(endpoint) {
		response, err = forwardIngressInprocRequest(ctx, r, endpoint)
	} else if rpcinproc.IsEndpoint(endpoint) {
		response, err = forwardRpcInprocRequest(ctx, r, endpoint)
	} else if webinproc.IsEndpoint(endpoint) {
		response, err = forwardWebInprocRequest(ctx, r, endpoint)
	} else {
		response, err = forwardHTTPRequest(ctx, r, endpoint, transport, preserveHost)
	}

	if err != nil {
		cancel()
		return nil, err
	}
	response.Body = newReadCloserWithCancel(response.Body, cancel)
	return response, nil
}

func ForwardUpgrade(w http.ResponseWriter, r *http.Request, endpoint string, log *logger.Logger) (bool, error) {
	return ForwardUpgradeWithTransport(w, r, endpoint, nil, log)
}

func ForwardUpgradeWithTransport(w http.ResponseWriter, r *http.Request, endpoint string, transport http.RoundTripper, log *logger.Logger) (bool, error) {
	if !httputil.IsUpgradeRequest(r) {
		return false, nil
	}
	if ingressinproc.IsEndpoint(endpoint) {
		return true, ingressinproc.ServeUpgrade(endpoint+r.URL.RequestURI(), w, r)
	}
	if !isHTTPEndpoint(endpoint) {
		return false, nil
	}
	return true, httputil.ForwardUpgrade(w, r, endpoint+r.URL.RequestURI(), transport, log)
}

func forwardIngressInprocRequest(ctx context.Context, r *http.Request, endpoint string) (*http.Response, error) {
	request := cloneForwardRequest(ctx, r)
	response, err := ingressinproc.RoundTrip(endpoint+r.URL.RequestURI(), request)
	if err != nil {
		return nil, normalizeForwardError(ctx, err)
	}
	return response, nil
}

func forwardRpcInprocRequest(ctx context.Context, r *http.Request, endpoint string) (*http.Response, error) {
	request := cloneForwardRequest(ctx, r)
	rpcRequest, err := rpchttp.DecodeRequest(request)
	if err != nil {
		return nil, invalidForwardRequestError(err)
	}
	rpcResponse, rpcErr := rpcinproc.RoundTrip(endpoint, rpcRequest)
	if rpcErr != nil {
		return nil, normalizeForwardError(ctx, rpcErr)
	}
	recorder := httptest.NewRecorder()
	if err := rpchttp.WriteResponse(recorder, request, rpcResponse); err != nil {
		return nil, err
	}
	return recorder.Result(), nil
}

func forwardWebInprocRequest(ctx context.Context, r *http.Request, endpoint string) (*http.Response, error) {
	request := cloneForwardRequest(ctx, r)
	registeredEndpoint, targetPath := splitWebInprocEndpoint(endpoint, r.URL.Path)
	request.URL.Path = targetPath
	request.URL.RawPath = ""
	request.RequestURI = request.URL.RequestURI()

	response, err := webinproc.RoundTrip(registeredEndpoint, request)
	if err != nil {
		return nil, normalizeForwardError(ctx, err)
	}
	return response, nil
}

func forwardHTTPRequest(ctx context.Context, r *http.Request, endpoint string, transport http.RoundTripper, preserveHost bool) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, r.Method, endpoint+r.URL.RequestURI(), r.Body)
	if err != nil {
		return nil, err
	}
	if preserveHost && r.Host != "" {
		request.Host = r.Host
	}
	request.Header = r.Header.Clone()

	var response *http.Response
	if transport == nil {
		response, err = do(request)
	} else {
		response, err = transport.RoundTrip(request)
	}
	if err != nil {
		return nil, normalizeForwardError(ctx, err)
	}
	return response, nil
}

func isHTTPEndpoint(endpoint string) bool {
	return strings.HasPrefix(endpoint, "http://") || strings.HasPrefix(endpoint, "https://")
}
