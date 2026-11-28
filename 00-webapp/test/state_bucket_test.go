// The state bucket, applied end to end against the emulator and then read back
// through the S3 API.
//
// What this tier buys over `terraform test` is the API's own opinion: an encryption
// rule the service actually stores, a lifecycle rule it accepts and returns, a policy
// document it parses. mock_provider can only prove what the configuration resolves to.
//
// What it does NOT buy, and must not be read as: enforcement. The emulator does not
// evaluate resource policies, and it runs here with signature checking off, so nothing
// is ever denied. The policy subtest is named for what it actually checks.
//
// One apply, many subtests, deliberately. The apply is the expensive part -- the
// lifecycle configuration alone takes the better part of a minute against this
// emulator -- and an assertion per apply would turn a five-second suite into a
// five-minute one for no extra coverage. The subtests only read, so they cannot
// interfere with each other.
package test

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fixtureDir = "fixtures/state-bucket"

func TestStateBucket(t *testing.T) {
	// Unique per run because the emulator holds one account and one region: two runs
	// sharing a name collide, and a name left behind by a crashed run fails the next
	// apply on a bucket it did not create.
	bucket := strings.ToLower("tf-state-" + random.UniqueId())

	opts := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: fixtureDir,
		Vars: map[string]interface{}{
			"state_bucket_name": bucket,
			"region":            emulatorRegion,
		},
		EnvVars: terraformEnv(),
		NoColor: true,
	})

	// Runs even when a subtest fails. The emulator's state dies with the process, so
	// this is not about leaking resources -- it is about the next test in the same run
	// starting from a known-empty account, and about `destroy` itself being exercised.
	// The fixture has no `prevent_destroy` for exactly this reason; the real bucket in
	// aws-infrastructure/ does.
	t.Cleanup(func() { terraform.Destroy(t, opts) })

	terraform.InitAndApply(t, opts)

	// The name terraform reports, not the one that went in: an output that disagrees
	// with the input is a bug this would otherwise miss.
	require.Equal(t, bucket, terraform.Output(t, opts, "state_bucket_name"))

	client := s3Client(t)
	ctx := context.Background()

	t.Run("versioning is enabled", func(t *testing.T) {
		out, err := client.GetBucketVersioning(ctx, &s3.GetBucketVersioningInput{
			Bucket: aws.String(bucket),
		})
		require.NoError(t, err)

		// Versioning is the whole durability story for a state bucket: it is what
		// makes a truncated or corrupted state file recoverable.
		assert.Equal(t, types.BucketVersioningStatusEnabled, out.Status)
	})

	t.Run("encryption is SSE-S3 with a bucket key", func(t *testing.T) {
		out, err := client.GetBucketEncryption(ctx, &s3.GetBucketEncryptionInput{
			Bucket: aws.String(bucket),
		})
		require.NoError(t, err)
		require.NotNil(t, out.ServerSideEncryptionConfiguration)
		require.Len(t, out.ServerSideEncryptionConfiguration.Rules, 1)

		rule := out.ServerSideEncryptionConfiguration.Rules[0]
		require.NotNil(t, rule.ApplyServerSideEncryptionByDefault)
		assert.Equal(t, types.ServerSideEncryptionAes256,
			rule.ApplyServerSideEncryptionByDefault.SSEAlgorithm)
		assert.True(t, aws.ToBool(rule.BucketKeyEnabled))
	})

	t.Run("public access is blocked four ways", func(t *testing.T) {
		out, err := client.GetPublicAccessBlock(ctx, &s3.GetPublicAccessBlockInput{
			Bucket: aws.String(bucket),
		})
		require.NoError(t, err)
		require.NotNil(t, out.PublicAccessBlockConfiguration)

		// All four, not three: each closes a different route to the same mistake.
		cfg := out.PublicAccessBlockConfiguration
		assert.True(t, aws.ToBool(cfg.BlockPublicAcls), "BlockPublicAcls")
		assert.True(t, aws.ToBool(cfg.BlockPublicPolicy), "BlockPublicPolicy")
		assert.True(t, aws.ToBool(cfg.IgnorePublicAcls), "IgnorePublicAcls")
		assert.True(t, aws.ToBool(cfg.RestrictPublicBuckets), "RestrictPublicBuckets")
	})

	t.Run("object ownership is enforced", func(t *testing.T) {
		out, err := client.GetBucketOwnershipControls(ctx, &s3.GetBucketOwnershipControlsInput{
			Bucket: aws.String(bucket),
		})
		require.NoError(t, err)
		require.NotNil(t, out.OwnershipControls)
		require.Len(t, out.OwnershipControls.Rules, 1)

		// BucketOwnerEnforced turns ACLs off entirely, which is what makes the public
		// access block the only thing anyone has to reason about.
		assert.Equal(t, types.ObjectOwnershipBucketOwnerEnforced,
			out.OwnershipControls.Rules[0].ObjectOwnership)
	})

	t.Run("noncurrent versions expire", func(t *testing.T) {
		out, err := client.GetBucketLifecycleConfiguration(ctx, &s3.GetBucketLifecycleConfigurationInput{
			Bucket: aws.String(bucket),
		})
		require.NoError(t, err)
		require.Len(t, out.Rules, 1)

		rule := out.Rules[0]
		assert.Equal(t, "expire-noncurrent-versions", aws.ToString(rule.ID))
		assert.Equal(t, types.ExpirationStatusEnabled, rule.Status)

		// Versioning with no expiry is a bucket that grows forever.
		require.NotNil(t, rule.NoncurrentVersionExpiration)
		assert.EqualValues(t, 90, aws.ToInt32(rule.NoncurrentVersionExpiration.NoncurrentDays))

		require.NotNil(t, rule.AbortIncompleteMultipartUpload)
		assert.EqualValues(t, 7, aws.ToInt32(rule.AbortIncompleteMultipartUpload.DaysAfterInitiation))
	})

	// Stored and parseable -- not enforced. The emulator does not evaluate resource
	// policies, so this cannot tell you whether insecure transport would actually be
	// denied. That needs a real account.
	t.Run("the TLS-only policy is stored", func(t *testing.T) {
		out, err := client.GetBucketPolicy(ctx, &s3.GetBucketPolicyInput{
			Bucket: aws.String(bucket),
		})
		require.NoError(t, err)
		require.NotNil(t, out.Policy)

		// S3 may hand the document back percent-encoded.
		raw := aws.ToString(out.Policy)
		if decoded, derr := url.QueryUnescape(raw); derr == nil && strings.Contains(decoded, "Statement") {
			raw = decoded
		}

		var doc struct {
			Statement []struct {
				Sid       string                            `json:"Sid"`
				Effect    string                            `json:"Effect"`
				Condition map[string]map[string]interface{} `json:"Condition"`
			} `json:"Statement"`
		}
		require.NoError(t, json.Unmarshal([]byte(raw), &doc), "policy was not JSON: %s", raw)
		require.Len(t, doc.Statement, 1)

		st := doc.Statement[0]
		assert.Equal(t, "DenyInsecureTransport", st.Sid)
		assert.Equal(t, "Deny", st.Effect)

		// The condition is the statement. A Deny on s3:* without it denies everything.
		require.Contains(t, st.Condition, "Bool")
		assert.Contains(t, st.Condition["Bool"], "aws:SecureTransport")
	})
}
