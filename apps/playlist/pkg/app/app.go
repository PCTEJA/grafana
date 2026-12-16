// Package app is the playlist app. Playlists need no code of their own: the
// app admits every playlist and converts between v0alpha1 and v1, which have
// the same schema. It is written with grafana-plugin-sdk-go/v3 handlers, so it
// can run as a plugin process or, as Grafana runs it, in Grafana's own process.
package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	pluginproto "github.com/grafana/grafana-plugin-sdk-go/v3/genproto/v3/plugin"
	"github.com/grafana/grafana-plugin-sdk-go/v3/plugin"

	v1 "github.com/grafana/grafana/apps/playlist/pkg/v3apis/playlist/v1"
)

// New returns the playlist app's handlers.
func New() plugin.Handlers {
	return plugin.Handlers{Admission: admission{}, Conversion: conversion{}}
}

// admission admits every playlist. The manifest declares admission, so the
// app answers it.
type admission struct{}

func (admission) AdmissionReview(context.Context, *pluginproto.AdmissionReviewRequest) (*pluginproto.AdmissionReviewResponse, error) {
	return pluginproto.AdmissionReviewResponse_builder{Allowed: new(true)}.Build(), nil
}

// conversion converts playlists between versions. They have the same schema,
// so only the apiVersion changes. It must be set: callers such as the router
// check the converted object's apiVersion, as Kubernetes does for conversion
// webhooks.
type conversion struct{}

func (conversion) ConvertObjects(_ context.Context, req *pluginproto.ConvertObjectsRequest) (*pluginproto.ConvertObjectsResponse, error) {
	target := req.GetTarget()
	if target.GetGroup() != v1.APIGroup || target.GetKind() != "Playlist" {
		return conversionError(req, fmt.Sprintf("playlist converts only playlists, not %s %s", target.GetGroup(), target.GetKind())), nil
	}
	converted := make([]*pluginproto.ConvertObjectsResponse_Object, 0, len(req.GetObjects()))
	for _, raw := range req.GetObjects() {
		out := &v1.Playlist{}
		if err := json.Unmarshal(raw, out); err != nil {
			return conversionError(req, fmt.Sprintf("reading the playlist: %v", err)), nil
		}
		if out.Kind != "Playlist" {
			return conversionError(req, fmt.Sprintf("playlist converts only playlists, not %q", out.Kind)), nil
		}
		out.APIVersion = v1.APIGroup + "/" + target.GetVersion()
		b, err := json.Marshal(out)
		if err != nil {
			return nil, err
		}
		converted = append(converted, pluginproto.ConvertObjectsResponse_Object_builder{Raw: b}.Build())
	}
	return pluginproto.ConvertObjectsResponse_builder{Uid: new(req.GetUid()), Converted: converted}.Build(), nil
}

func conversionError(req *pluginproto.ConvertObjectsRequest, message string) *pluginproto.ConvertObjectsResponse {
	return pluginproto.ConvertObjectsResponse_builder{
		Uid: new(req.GetUid()),
		Error: pluginproto.StatusResult_builder{
			Status:  new("Failure"),
			Code:    new(int32(http.StatusBadRequest)),
			Reason:  new("BadRequest"),
			Message: new(message),
		}.Build(),
	}.Build()
}
