package app

import (
	"context"
	"encoding/json"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	pluginv3 "github.com/grafana/grafana-plugin-sdk-go/v3/genproto/pluginv3"

	v1 "github.com/grafana/grafana/apps/preferences/pkg/v3apis/preferences/v1"
)

// admission validates preferences on create and update. v1alpha1 has the same
// schema as v1, so both are read as v1.
type admission struct {
	config *Config
}

func (a admission) AdmissionReview(_ context.Context, req *pluginv3.AdmissionReviewRequest) (*pluginv3.AdmissionReviewResponse, error) {
	if kind := req.GetKind(); kind.GetGroup() != v1.APIGroup || kind.GetKind() != "Preferences" {
		return deny(apierrors.NewBadRequest("preferences admits only preferences")), nil
	}
	switch req.GetOperation() {
	case pluginv3.AdmissionReviewRequest_OPERATION_CREATE, pluginv3.AdmissionReviewRequest_OPERATION_UPDATE:
	default:
		return pluginv3.AdmissionReviewResponse_builder{Allowed: new(true)}.Build(), nil
	}

	p := &v1.Preferences{}
	if err := json.Unmarshal(req.GetObjectBytes(), p); err != nil {
		return deny(apierrors.NewBadRequest(fmt.Sprintf("reading the preferences object: %v", err))), nil
	}
	if err := a.config.validate(p); err != nil {
		return deny(err), nil
	}
	return pluginv3.AdmissionReviewResponse_builder{Allowed: new(true)}.Build(), nil
}

// deny refuses the request with err's status, field causes included.
func deny(err error) *pluginv3.AdmissionReviewResponse {
	status := apierrors.NewInternalError(err).Status()
	if apiStatus, ok := err.(apierrors.APIStatus); ok { //nolint:errorlint // the status error is the error itself
		status = apiStatus.Status()
	}
	result := pluginv3.StatusResult_builder{
		Status:  &status.Status,
		Reason:  new(string(status.Reason)),
		Message: &status.Message,
		Code:    &status.Code,
	}
	if d := status.Details; d != nil {
		causes := make([]*pluginv3.StatusCause, 0, len(d.Causes))
		for _, c := range d.Causes {
			causes = append(causes, pluginv3.StatusCause_builder{
				Reason:  new(string(c.Type)),
				Message: &c.Message,
				Field:   &c.Field,
			}.Build())
		}
		result.Details = pluginv3.StatusDetails_builder{
			Name:   &d.Name,
			Group:  &d.Group,
			Kind:   &d.Kind,
			Causes: causes,
		}.Build()
	}
	return pluginv3.AdmissionReviewResponse_builder{Allowed: new(false), Error: result.Build()}.Build()
}
