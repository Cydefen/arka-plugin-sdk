package postgresql

import (
	"context"
	"net"
	"testing"

	arkapluginv1 "github.com/Cydefen/arka-plugin-sdk/go/arkapluginv1"
	"github.com/Cydefen/arka-plugin-sdk/go/conformance"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestTwoIndependentInstancesPassConformance(t *testing.T) {
	t.Parallel()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	arkapluginv1.RegisterPluginServiceServer(server, Server{})
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	connection, err := grpc.NewClient(
		"passthrough:///postgresql-reference",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
	)
	if err != nil {
		t.Fatalf("connect reference plugin: %v", err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	client := arkapluginv1.NewPluginServiceClient(connection)
	first := conformance.Instance{
		ID: "postgres-production", RevisionID: "revision-001",
		ConfigJSON:    []byte(`{"host":"postgres.internal","port":5432,"database":"app","capture_mode":"logical","username":"backup","ssl_mode":"verify-full"}`),
		SecretHandles: map[string]string{"password": "vault-secret-production"},
	}
	second := conformance.Instance{
		ID: "postgres-analytics", RevisionID: "revision-007",
		ConfigJSON:    []byte(`{"host":"analytics.internal","port":5433,"database":"warehouse","capture_mode":"physical"}`),
		SecretHandles: map[string]string{},
	}
	if err := conformance.Run(context.Background(), client, first, second); err != nil {
		t.Fatalf("conformance: %v", err)
	}
}

func TestInlinePasswordIsRejected(t *testing.T) {
	t.Parallel()
	response, err := (Server{}).ValidateConfig(context.Background(), &arkapluginv1.ValidateConfigRequest{
		Instance: &arkapluginv1.InstanceConfiguration{
			PluginInstanceId: "postgres-production", ConfigRevisionId: "revision-001",
			ConfigJson: []byte(`{"host":"db","port":5432,"database":"app","capture_mode":"logical","password":"plaintext"}`),
		},
	})
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if response.GetValid() || len(response.GetIssues()) == 0 {
		t.Fatal("inline password was accepted")
	}
}
