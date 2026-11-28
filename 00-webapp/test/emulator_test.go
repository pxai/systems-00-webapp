// Shared setup for the integration suite: where the emulator is, and a client that
// trusts it.
//
// Everything here assumes AWS Emulator, not AWS. No test in this package may be
// pointed at a real account -- see TestMain.
package test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const (
	defaultEndpoint = "https://127.0.0.1:9297"

	// The emulator's own default, and the only safe choice: it keeps nothing apart by
	// region, and it refuses every opt-in region (eu-south-1, eu-south-2, af-south-1,
	// ap-east-1, me-south-1, il-central-1) with an authentication error rather than a
	// useful one. The scenario's real region is eu-west-1; a test that cares about a
	// region-derived name passes its own instead of reading this.
	emulatorRegion = "us-east-1"

	// Accepted because the emulator runs with signature checking off, which is sound
	// only because it is published on loopback. Never replace these with real keys: a
	// suite that can reach real AWS is a suite that can create real infrastructure.
	emulatorKeyID  = "test"
	emulatorSecret = "test"
)

// endpoint is where the emulator is listening. Overridable so a second suite can run
// against its own emulator on another port -- one emulator holds one region and one
// account, so parallel suites need separate processes rather than separate prefixes.
func endpoint() string {
	if e := os.Getenv("AWS_ENDPOINT_URL"); e != "" {
		return e
	}
	return defaultEndpoint
}

// caBundle is this run's certificate. The emulator generates a new CA every start, so
// this is a path to read at use, never a file to commit or cache.
func caBundle() string {
	if b := os.Getenv("AWS_CA_BUNDLE"); b != "" {
		return b
	}
	return os.Getenv("HOME") + "/.aws/emulator/9297/ca.pem"
}

// tlsConfig trusts this run's CA on top of the system roots. Verification is never
// disabled: an integration suite that skips it proves the API answered, not that it
// answered over a connection anyone could have made.
func tlsConfig() (*tls.Config, error) {
	pem, err := os.ReadFile(caBundle())
	if err != nil {
		return nil, fmt.Errorf("reading the emulator CA at %s: %w", caBundle(), err)
	}

	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("no certificate found in %s", caBundle())
	}

	return &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}, nil
}

// httpClient is for the health probe only -- net/http knows nothing about
// AWS_CA_BUNDLE, so the CA has to be installed by hand. The SDK gets its own client
// in s3Client.
func httpClient() (*http.Client, error) {
	tc, err := tlsConfig()
	if err != nil {
		return nil, err
	}

	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: &http.Transport{TLSClientConfig: tc},
	}, nil
}

// s3Client talks to the emulator. Path-style addressing is not a preference: the
// endpoint is an IP address, and virtual-host style would put the bucket name in a
// hostname that cannot resolve and is not in the emulator's certificate.
func s3Client(t *testing.T) *s3.Client {
	t.Helper()

	tc, err := tlsConfig()
	if err != nil {
		t.Fatalf("building a TLS config for the emulator: %v", err)
	}

	// The SDK's own buildable client, not a plain *http.Client: when AWS_CA_BUNDLE is
	// set -- which it is for every run here -- LoadDefaultConfig tries to install that
	// bundle on whatever client it was given, and refuses anything without
	// WithTransportOptions.
	hc := awshttp.NewBuildableClient().WithTransportOptions(func(tr *http.Transport) {
		tr.TLSClientConfig = tc
	})

	cfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithRegion(emulatorRegion),
		awsconfig.WithHTTPClient(hc),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(emulatorKeyID, emulatorSecret, ""),
		),
	)
	if err != nil {
		t.Fatalf("loading AWS config: %v", err)
	}

	return s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint())
		o.UsePathStyle = true
	})
}

// terraformEnv is what points the AWS provider at the emulator. The provider reads
// all of these itself, which is the whole reason the fixture needs no emulator-aware
// provider block: pointing it somewhere else is a property of the run, not of the
// configuration.
func terraformEnv() map[string]string {
	return map[string]string{
		"AWS_ENDPOINT_URL":      endpoint(),
		"AWS_CA_BUNDLE":         caBundle(),
		"AWS_ACCESS_KEY_ID":     emulatorKeyID,
		"AWS_SECRET_ACCESS_KEY": emulatorSecret,
		"AWS_REGION":            emulatorRegion,
		"AWS_DEFAULT_REGION":    emulatorRegion,
		"AWS_S3_USE_PATH_STYLE": "true",

		// A real session token in the environment would be sent and rejected; an empty
		// one is ignored. Same for a profile naming a config this run does not have.
		"AWS_SESSION_TOKEN": "",
		"AWS_PROFILE":       "",
	}
}

// TestMain refuses to run the suite unless the emulator is up and answering, rather
// than letting every test fail separately on a connection error, and -- more
// importantly -- rather than letting a missing AWS_ENDPOINT_URL send an apply to a
// real account.
func TestMain(m *testing.M) {
	hc, err := httpClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nemulator not reachable: %v\n\nStart it with:  make emulator-up\n\n", err)
		os.Exit(1)
	}

	resp, err := hc.Get(endpoint() + "/__admin/health")
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nemulator not answering at %s: %v\n\nStart it with:  make emulator-up\n\n", endpoint(), err)
		os.Exit(1)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "\nemulator health check at %s returned %d\n\n", endpoint(), resp.StatusCode)
		os.Exit(1)
	}

	os.Exit(m.Run())
}
