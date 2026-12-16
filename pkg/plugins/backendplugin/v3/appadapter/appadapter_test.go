package appadapter

import (
	"testing"

	"github.com/stretchr/testify/require"

	pluginv3 "github.com/grafana/grafana-plugin-sdk-go/v3/genproto/pluginv3"
)

type dataDiagnosticsApp struct {
	fakeApp
	pluginv3.UnimplementedDataServiceServer
	pluginv3.UnimplementedDiagnosticsServiceServer
}

func TestServeOptsBindsOptionalServices(t *testing.T) {
	app := &dataDiagnosticsApp{}
	opts := ServeOpts(app)
	require.Same(t, app, opts.DataQuery)
	require.NotNil(t, opts.Health)
	require.NotNil(t, opts.Admission)
	require.NotNil(t, opts.Conversion)
	require.NotNil(t, opts.RouteHandler)

	opts = ServeOpts(&fakeApp{})
	require.Nil(t, opts.DataQuery)
	require.Nil(t, opts.Health)
}
