package app

import (
	"context"
	"encoding/json"
	"net/http"

	pluginv3 "github.com/grafana/grafana-plugin-sdk-go/v3/genproto/pluginv3"

	"github.com/grafana/grafana/apps/collections/pkg/v3apis/collections/v1alpha1"
)

// admission normalizes stars on create and update. The schema decides what a
// valid object is, so there is nothing else to check.
type admission struct{}

func (admission) AdmissionReview(_ context.Context, req *pluginv3.AdmissionReviewRequest) (*pluginv3.AdmissionReviewResponse, error) {
	if kind := req.GetKind(); kind.GetGroup() != v1alpha1.APIGroup || kind.GetKind() != "Stars" {
		return deny("collections admits only stars", http.StatusBadRequest), nil
	}
	switch req.GetOperation() {
	case pluginv3.AdmissionReviewRequest_OPERATION_CREATE, pluginv3.AdmissionReviewRequest_OPERATION_UPDATE:
	default:
		return pluginv3.AdmissionReviewResponse_builder{Allowed: new(true)}.Build(), nil
	}

	stars := &v1alpha1.Stars{}
	if err := json.Unmarshal(req.GetObjectBytes(), stars); err != nil {
		return deny("reading the stars object: "+err.Error(), http.StatusBadRequest), nil
	}
	stars.Spec.Normalize()
	raw, err := json.Marshal(stars)
	if err != nil {
		return nil, err
	}
	return pluginv3.AdmissionReviewResponse_builder{Allowed: new(true), ObjectBytes: raw}.Build(), nil
}

func deny(message string, code int32) *pluginv3.AdmissionReviewResponse {
	return pluginv3.AdmissionReviewResponse_builder{
		Allowed: new(false),
		Error: pluginv3.StatusResult_builder{
			Status:  new("Failure"),
			Reason:  new("BadRequest"),
			Message: &message,
			Code:    &code,
		}.Build(),
	}.Build()
}
