// Package postgresql is a non-destructive reference implementation of an
// application-aware Arka plugin. It never retains per-instance configuration.
package postgresql

import (
	"context"
	_ "embed"
	"encoding/json"
	"strings"
	"time"

	"github.com/Cydefen/arka-plugin-sdk/go/arkaplugin"
	arkapluginv1 "github.com/Cydefen/arka-plugin-sdk/go/arkapluginv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

//go:embed config.schema.json
var configSchema []byte

type Config struct {
	Host        string `json:"host"`
	Port        uint16 `json:"port"`
	Database    string `json:"database"`
	CaptureMode string `json:"capture_mode"`
	Username    string `json:"username,omitempty"`
	SSLMode     string `json:"ssl_mode,omitempty"`
}

// Server implements only side-effect-free lifecycle operations. It is safe to
// use as a starting point before capture/restore code is added in a sandbox.
type Server struct {
	arkapluginv1.UnimplementedPluginServiceServer
}

func (Server) Handshake(_ context.Context, request *arkapluginv1.HandshakeRequest) (*arkapluginv1.HandshakeResponse, error) {
	if request.GetAgentProtocolVersion() != arkaplugin.ProtocolVersion || request.GetNonce() == "" {
		return nil, status.Error(codes.FailedPrecondition, "incompatible protocol")
	}
	return &arkapluginv1.HandshakeResponse{
		PluginProtocolVersion: arkaplugin.ProtocolVersion,
		Nonce:                 request.GetNonce(),
		PackageDigestSha256:   strings.Repeat("0", 64),
	}, nil
}

func (Server) Describe(context.Context, *arkapluginv1.DescribeRequest) (*arkapluginv1.DescribeResponse, error) {
	return &arkapluginv1.DescribeResponse{
		Identity:      &arkapluginv1.PluginIdentity{Publisher: "com.cydefen.reference", Name: "postgresql", Version: "0.1.0-alpha.1"},
		ProtocolRange: ">=1.0.0 <2.0.0",
		RequiredCapabilities: []arkapluginv1.Capability{
			arkapluginv1.Capability_CAPABILITY_NETWORK_CONNECT,
			arkapluginv1.Capability_CAPABILITY_PROCESS_EXECUTE,
			arkapluginv1.Capability_CAPABILITY_DATABASE_CONNECT,
			arkapluginv1.Capability_CAPABILITY_SECRET_READ,
		},
		ConfigJsonSchema: append([]byte(nil), configSchema...),
		Platforms:        []string{"linux-amd64", "linux-arm64", "darwin-arm64", "windows-amd64"},
	}, nil
}

func (Server) ValidateConfig(_ context.Context, request *arkapluginv1.ValidateConfigRequest) (*arkapluginv1.ValidateConfigResponse, error) {
	issues := validateInstance(request.GetInstance())
	return &arkapluginv1.ValidateConfigResponse{Valid: len(issues) == 0, Issues: issues}, nil
}

func (Server) Health(_ context.Context, request *arkapluginv1.HealthRequest) (*arkapluginv1.HealthResponse, error) {
	if err := arkaplugin.ValidateLifecycle(request.GetLifecycle(), time.Now()); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid lifecycle scope")
	}
	if issues := validateInstance(request.GetInstance()); len(issues) != 0 {
		return &arkapluginv1.HealthResponse{State: "degraded", Code: "config_invalid", Summary: "instance configuration is invalid"}, nil
	}
	return &arkapluginv1.HealthResponse{State: "ready", Code: "configuration_valid", Summary: "configuration is valid; connection test is explicit"}, nil
}

func validateInstance(instance *arkapluginv1.InstanceConfiguration) []*arkapluginv1.ValidationIssue {
	if err := arkaplugin.ValidateInstance(instance); err != nil {
		return issue("/", "instance_invalid", "instance scope is invalid")
	}
	decoder := json.NewDecoder(strings.NewReader(string(instance.GetConfigJson())))
	decoder.DisallowUnknownFields()
	var config Config
	if err := decoder.Decode(&config); err != nil {
		return issue("/", "json_invalid", "configuration must match the published schema")
	}
	var issues []*arkapluginv1.ValidationIssue
	if strings.TrimSpace(config.Host) == "" {
		issues = append(issues, issue("/host", "required", "host is required")...)
	}
	if config.Port == 0 {
		issues = append(issues, issue("/port", "range", "port must be between 1 and 65535")...)
	}
	if strings.TrimSpace(config.Database) == "" {
		issues = append(issues, issue("/database", "required", "database is required")...)
	}
	if config.CaptureMode != "logical" && config.CaptureMode != "physical" {
		issues = append(issues, issue("/capture_mode", "enum", "capture_mode must be logical or physical")...)
	}
	if config.SSLMode != "" && config.SSLMode != "verify-full" && config.SSLMode != "verify-ca" && config.SSLMode != "require" {
		issues = append(issues, issue("/ssl_mode", "enum", "ssl_mode is not supported")...)
	}
	if _, inlinePassword := instance.GetSecretHandles()["password"]; config.Username != "" && !inlinePassword {
		issues = append(issues, issue("/secret_handles/password", "required", "username requires an opaque password handle")...)
	}
	return issues
}

func issue(path, code, message string) []*arkapluginv1.ValidationIssue {
	return []*arkapluginv1.ValidationIssue{{Path: path, Code: code, Message: message}}
}
