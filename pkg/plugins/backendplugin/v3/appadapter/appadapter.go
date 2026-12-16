// Package appadapter serves an app-sdk App over the grafana.plugin.v3
// services (admission, conversion and routes), and binds any data and health
// services the App implements.
//
// It is a copy of grafana-app-sdk's plugin/appadapter on the v3 protocol types
// of grafana-plugin-sdk-go/v3. Grafana uses it for core apps that are still
// written as an app-sdk App; apps written against plugin-sdk-go/v3 handlers do
// not need it.
package appadapter

import (
	"github.com/grafana/grafana-app-sdk/app"
	pluginv3 "github.com/grafana/grafana-plugin-sdk-go/v3/genproto/pluginv3"
	"github.com/grafana/grafana-plugin-sdk-go/v3/plugin/grpcplugin"
)

// ServeOpts returns the server options for the admission, conversion and route
// adapters for a, plus any DataServiceServer or health check implemented by a.
// Callers must set its PluginID and Authentication.
func ServeOpts(a app.App) grpcplugin.ServerOptions {
	opts := grpcplugin.ServerOptions{
		RouteHandler: NewRouteAdapter(a),
		Admission:    NewAdmissionAdapter(a),
		Conversion:   NewConversionAdapter(a),
	}
	if data, ok := a.(pluginv3.DataServiceServer); ok {
		opts.DataQuery = data
	}
	if diagnostics, ok := a.(pluginv3.DiagnosticsServiceServer); ok {
		opts.Health = diagnostics.CheckHealth
	}
	return opts
}
