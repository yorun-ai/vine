package webproxy

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"uuid"

	"go.yorun.ai/vine/internal/core/logger"
	webinproc "go.yorun.ai/vine/internal/core/web/inproc"
	"go.yorun.ai/vine/internal/util/httputil"
)

var webProxyLogger = logger.New("daemon:link:webproxy")

func (p *WebProxy) handleIn(w http.ResponseWriter, r *http.Request) {
	route, suffix, err := p.resolveInboundRoute(r.URL.Path)
	if err != nil {
		writeInboundError(w, err)
		return
	}

	targetEndpoint := route.endpoint
	if webinproc.IsEndpoint(targetEndpoint) {
		p.forwardInboundInproc(w, r, targetEndpoint, route.path+suffix)
		return
	}

	p.forwardInbound(w, r, targetEndpoint+suffix)
}

func parseInstanceScopedWebProxyPath(path string) (appInstanceID uuid.UUID, webName string, suffix string, err error) {
	parts := strings.SplitN(strings.TrimPrefix(path, "/"), "/", 3)
	if len(parts) < 2 || parts[0] == "" {
		return uuid.UUID{}, "", "", errors.New("missing app instance id")
	}

	appInstanceID, err = uuid.Parse(parts[0])
	if err != nil {
		return uuid.UUID{}, "", "", errors.New("invalid app instance id")
	}

	webName = parts[1]
	if webName == "" {
		return uuid.UUID{}, "", "", errors.New("missing web name")
	}

	if len(parts) == 2 {
		return appInstanceID, webName, "", nil
	}
	return appInstanceID, webName, "/" + parts[2], nil
}

func (p *WebProxy) resolveInboundRoute(path string) (*_WebRoute, string, error) {
	appInstanceID, webName, suffix, err := parseInstanceScopedWebProxyPath(path)
	if err != nil {
		return nil, "", err
	}

	route, ok := p.webRouteByInstanceID(appInstanceID, webName)
	if !ok {
		return nil, "", errWebEndpointUnavailable
	}

	return route, suffix, nil
}

func (p *WebProxy) forwardInboundInproc(w http.ResponseWriter, r *http.Request, targetEndpoint string, targetPath string) {
	if httputil.IsUpgradeRequest(r) {
		req := r.Clone(r.Context())
		req.URL.Path = targetPath
		req.RequestURI = targetPath
		if req.URL.RawQuery != "" {
			req.RequestURI += "?" + req.URL.RawQuery
		}
		if err := webinproc.ServeUpgrade(targetEndpoint, w, req); err != nil {
			http.Error(w, "proxy websocket request failed", http.StatusServiceUnavailable)
		}
		return
	}

	req := r.Clone(r.Context())
	req.URL.Path = targetPath
	req.RequestURI = req.URL.Path

	resp, err := webinproc.RoundTrip(targetEndpoint, req)
	if err != nil {
		status := http.StatusServiceUnavailable
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
			status = http.StatusBadGateway
		}
		if errors.Is(err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		http.Error(w, "proxy request failed", status)
		return
	}

	defer resp.Body.Close()
	httputil.CopyHeader(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)
	resp.Request = r
	if transferred, err := httputil.CopyResponseBody(w, resp); err != nil {
		expected, known := httputil.ResponseBodyLength(resp)
		httputil.LogResponseTransferError(r.Context(), webProxyLogger, err, "phase", "body", "expectedLength", expected, "lengthKnown", known, "transferredBytes", transferred)
		panic(http.ErrAbortHandler)
	}
}

func (p *WebProxy) forwardInbound(w http.ResponseWriter, r *http.Request, targetURL string) {
	targetURL = appendRequestQuery(targetURL, r.URL.RawQuery)
	if httputil.IsUpgradeRequest(r) {
		if err := httputil.ForwardUpgrade(w, r, targetURL, nil, webProxyLogger); err != nil {
			http.Error(w, "proxy websocket request failed", http.StatusServiceUnavailable)
		}
		return
	}

	targetReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, r.Body)
	if err != nil {
		http.Error(w, "proxy request failed", http.StatusServiceUnavailable)
		return
	}
	if r.Host != "" {
		targetReq.Host = r.Host
	}

	httputil.CopyHeader(targetReq.Header, r.Header)

	resp, err := p.transport.RoundTrip(targetReq)
	if err != nil {
		status := http.StatusServiceUnavailable
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
			status = http.StatusBadGateway
		}
		if errors.Is(err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		http.Error(w, "proxy request failed", status)
		return
	}

	defer resp.Body.Close()
	httputil.CopyHeader(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)
	resp.Request = r
	if transferred, err := httputil.CopyResponseBody(w, resp); err != nil {
		expected, known := httputil.ResponseBodyLength(resp)
		httputil.LogResponseTransferError(r.Context(), webProxyLogger, err, "phase", "body", "expectedLength", expected, "lengthKnown", known, "transferredBytes", transferred)
		panic(http.ErrAbortHandler)
	}
}
