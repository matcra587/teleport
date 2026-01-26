package web

import (
	"net/http"

	proto "github.com/gravitational/teleport/api/client/proto"
	mfav1 "github.com/gravitational/teleport/api/gen/proto/go/teleport/mfa/v1"
	"github.com/gravitational/teleport/lib/client"
	"github.com/gravitational/teleport/lib/httplib"
	"github.com/gravitational/trace"
	"github.com/julienschmidt/httprouter"
)

// browserMFASessionInfo contains the information needed to complete a browser MFA challenge.
type browserMFASessionInfo struct {
	// Scope is the MFA challenge scope for this session.
	Scope mfav1.ChallengeScope `json:"scope"`
}

// getBrowserMFASession returns information about a browser MFA session.
func (h *Handler) getBrowserMFASession(_ http.ResponseWriter, r *http.Request, params httprouter.Params, sctx *SessionContext) (any, error) {
	requestID := params.ByName("request_id")
	if requestID == "" {
		return nil, trace.BadParameter("request is missing request ID")
	}

	// Get the MFA session data to retrieve the scope.
	proxyClient := h.GetProxyClient()
	protoResp, err := proxyClient.GetMFASSOSessionChallengeExtension(r.Context(), &proto.GetMFASSOSessionChallengeExtensionRequest{
		SessionId: requestID,
		Username:  sctx.GetUser(),
	})
	if err != nil {
		return nil, trace.Wrap(err)
	}

	return &browserMFASessionInfo{
		Scope: protoResp.ChallengeExtensions.Scope,
	}, nil
}

func (h *Handler) putBrowserMFA(_ http.ResponseWriter, r *http.Request, params httprouter.Params, sctx *SessionContext) (any, error) {
	requestID := params.ByName("request_id")
	if requestID == "" {
		return "", trace.BadParameter("request is missing request ID")
	}

	var req client.MFAChallengeResponse
	if err := httplib.ReadResourceJSON(r, &req); err != nil {
		return nil, trace.Wrap(err)
	}

	mfaResp, err := req.GetOptionalMFAResponseProtoReq()
	if err != nil {
		return nil, trace.Wrap(err)
	}

	if mfaResp == nil {
		return nil, trace.Errorf("mfa resp is nil")
	}

	proxyClient := h.GetProxyClient()

	redirectURL, err := proxyClient.ValidateBrowserMFAChallenge(r.Context(), requestID, mfaResp)
	if err != nil {
		return nil, trace.Wrap(err)
	}

	return redirectURL, nil
}
