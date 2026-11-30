package coakka_v2_connector

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Security is borrowed only through synchronous create. cgocheck2 must accept
// the nested record, and invalid credentials must remain an ordinary refusal.
func TestLaneSecurityConstructionBorrow(t *testing.T) {
	root := tlsFixtureRoot(t)
	library, err := (RuntimeLibraryResolver{}).Resolve(os.Getenv("COAKKA_RUNTIME_LIB"))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []uint32{1, 2} {
		for _, invalid := range []bool{false, true} {
			for _, kind := range []string{"file", "file-owned", "stream", "stream-owned"} {
				name := fmt.Sprintf("%s/mode%d/invalid%t", kind, mode, invalid)
				t.Run(name, func(t *testing.T) {
					defer func() {
						if value := recover(); value != nil {
							t.Errorf("synchronous security borrowing panicked: %v", value)
						}
					}()
					key := filepath.Join(root, "server.key")
					if invalid {
						key = filepath.Join(root, "client.key")
					}
					fileConfig := DefaultFileLaneConfig()
					fileConfig.Security = &FileLaneSecurityConfig{Mode: FileLaneSecurityMode(mode), CredentialGeneration: 1,
						CredentialID: "file", CACertificateFile: filepath.Join(root, "ca.pem"),
						IdentityCertificateFile: filepath.Join(root, "server.pem"), PrivateKeyFile: key}
					streamConfig := DefaultStreamLaneConfig()
					streamConfig.Security = &StreamLaneSecurityConfig{Mode: StreamLaneSecurityMode(mode), CredentialGeneration: 1,
						CredentialID: "stream", CACertificateFile: filepath.Join(root, "ca.pem"),
						IdentityCertificateFile: filepath.Join(root, "server.pem"), PrivateKeyFile: key}
					owner := LaneOwnerConfig{OwnerInstanceID: "borrow-test", AdvertisedHost: "127.0.0.1"}
					runtime.GC()
					var lane interface{ Close() error }
					var err error
					switch kind {
					case "file":
						lane, err = OpenFileLane(fileConfig, library)
					case "file-owned":
						lane, err = OpenOwnedFileLane(fileConfig, owner, library)
					case "stream":
						lane, err = OpenStreamLane(streamConfig, library)
					case "stream-owned":
						lane, err = OpenOwnedStreamLane(streamConfig, owner, library)
					}
					if invalid {
						if err == nil {
							_ = lane.Close()
							t.Fatal("mismatched key unexpectedly accepted")
						}
					} else {
						if err != nil {
							t.Fatal(err)
						}
						if err := lane.Close(); err != nil {
							t.Fatal(err)
						}
					}
					runtime.GC()
				})
			}
		}
	}
}

func tlsFixtureRoot(t *testing.T) string {
	t.Helper()
	root := strings.TrimSpace(os.Getenv("COAKKA_TLS_FIXTURE_ROOT"))
	if root == "" {
		t.Skip("COAKKA_TLS_FIXTURE_ROOT is required for security borrowing cases")
	}
	return root
}
