resource "aws_s3_bucket" "tf_state" {
  # Four checkov findings accepted here rather than fixed, because each fix is a second
  # bucket or a second region that this bootstrap would then have to exempt from the
  # same rule. Versioning plus a 90-day noncurrent retention is the durability story.
  #
  # checkov:skip=CKV_AWS_145: SSE-S3 by design. A CMK adds a key policy that every
  #   principal reading state must also be granted, for a bucket whose only contents
  #   are this account's own state files.
  # checkov:skip=CKV_AWS_18: server access logging needs a target bucket, which this
  #   configuration would have to create and then exempt from this same check. S3 data
  #   events in CloudTrail are the account-level answer.
  # checkov:skip=CKV_AWS_144: cross-region replication needs a destination bucket, a
  #   second region and a replication role before any environment has a backend.
  # checkov:skip=CKV2_AWS_62: nothing consumes events from the state bucket.
  bucket = var.state_bucket_name

  lifecycle {
    prevent_destroy = true
  }
}

resource "aws_s3_bucket_ownership_controls" "tf_state" {
  bucket = aws_s3_bucket.tf_state.id

  rule {
    object_ownership = "BucketOwnerEnforced"
  }
}

resource "aws_s3_bucket_public_access_block" "tf_state" {
  bucket = aws_s3_bucket.tf_state.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_versioning" "tf_state" {
  bucket = aws_s3_bucket.tf_state.id

  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "tf_state" {
  bucket = aws_s3_bucket.tf_state.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
    bucket_key_enabled = true
  }
}

resource "aws_s3_bucket_lifecycle_configuration" "tf_state" {
  bucket     = aws_s3_bucket.tf_state.id
  depends_on = [aws_s3_bucket_versioning.tf_state]

  rule {
    id     = "expire-noncurrent-versions"
    status = "Enabled"

    filter {}

    noncurrent_version_expiration {
      noncurrent_days = var.noncurrent_version_retention_days
    }

    abort_incomplete_multipart_upload {
      days_after_initiation = 7
    }
  }
}

resource "aws_s3_bucket_policy" "tf_state" {
  bucket = aws_s3_bucket.tf_state.id
  policy = data.aws_iam_policy_document.tf_state.json

  depends_on = [aws_s3_bucket_public_access_block.tf_state]
}

data "aws_iam_policy_document" "tf_state" {
  statement {
    sid    = "DenyInsecureTransport"
    effect = "Deny"

    principals {
      type        = "AWS"
      identifiers = ["*"]
    }

    actions = ["s3:*"]

    resources = [
      aws_s3_bucket.tf_state.arn,
      "${aws_s3_bucket.tf_state.arn}/*",
    ]

    condition {
      test     = "Bool"
      variable = "aws:SecureTransport"
      values   = ["false"]
    }
  }
}
