// Package conformance verifies the portable Arka plugin contract.
package conformance

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	arkapluginv1 "github.com/Cydefen/arka-plugin-sdk/go/arkapluginv1"
)

// Instance is one independent configuration of an installed package.
type Instance struct {
	ID            string
	RevisionID    string
	ConfigJSON    []byte
	SecretHandles map[string]string
}

// Run exercises negotiation and two independent instances of the same plugin
// package. It returns an error suitable for tests in any Go testing framework.
func Run(ctx context.Context, client arkapluginv1.PluginServiceClient, first, second Instance) error {
	if first.ID == second.ID || bytes.Equal(first.ConfigJSON, second.ConfigJSON) {
		return fmt.Errorf("conformance requires two distinct plugin instances and configurations")
	}
	var nonceBytes [24]byte
	if _, err := rand.Read(nonceBytes[:]); err != nil {
		return fmt.Errorf("generate handshake nonce: %w", err)
	}
	nonce := hex.EncodeToString(nonceBytes[:])
	handshake, err := client.Handshake(ctx, &arkapluginv1.HandshakeRequest{
		AgentProtocolVersion: "1.0.0", Nonce: nonce,
	})
	if err != nil || handshake.GetNonce() != nonce || handshake.GetPluginProtocolVersion() == "" || len(handshake.GetPackageDigestSha256()) != 64 {
		return fmt.Errorf("invalid handshake response: %w", err)
	}
	description, err := client.Describe(ctx, &arkapluginv1.DescribeRequest{})
	if err != nil || description.GetIdentity().GetPublisher() == "" || description.GetIdentity().GetName() == "" ||
		description.GetIdentity().GetVersion() == "" || len(description.GetConfigJsonSchema()) == 0 || len(description.GetPlatforms()) == 0 {
		return fmt.Errorf("invalid plugin description: %w", err)
	}
	for _, instance := range []Instance{first, second, first} {
		configuration := &arkapluginv1.InstanceConfiguration{
			PluginInstanceId: instance.ID, ConfigRevisionId: instance.RevisionID,
			ConfigJson: bytes.Clone(instance.ConfigJSON), SecretHandles: instance.SecretHandles,
		}
		validated, validateErr := client.ValidateConfig(ctx, &arkapluginv1.ValidateConfigRequest{Instance: configuration})
		if validateErr != nil || !validated.GetValid() || len(validated.GetIssues()) != 0 {
			return fmt.Errorf("instance %s failed validation: %w", instance.ID, validateErr)
		}
		lifecycle := &arkapluginv1.LifecycleContext{
			RequestId:          "conformance-request-" + instance.ID,
			JobId:              "conformance-job-" + instance.ID,
			PluginInstanceId:   instance.ID,
			IdempotencyKey:     "conformance-attempt-1",
			DeadlineUnixMillis: time.Now().Add(time.Minute).UnixMilli(),
		}
		health, healthErr := client.Health(ctx, &arkapluginv1.HealthRequest{Lifecycle: lifecycle, Instance: configuration})
		if healthErr != nil || health.GetState() == "" || health.GetCode() == "" {
			return fmt.Errorf("instance %s has invalid health: %w", instance.ID, healthErr)
		}
	}
	return nil
}
