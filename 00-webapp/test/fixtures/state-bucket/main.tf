# The state bucket's shape, as a fixture the integration suite owns.
#
# It is NOT aws-infrastructure/. Two deliberate differences, and both are the reason
# this file exists rather than the suite pointing at the real root:
#
#  1. The provider is 5.x. aws-infrastructure pins ~> 6.0, and provider 6 reads every
#     bucket's tags through S3 Control ListTagsForResource -- an endpoint the SDK
#     prefixes with the account id (000000000000.<host>), which does not resolve, is
#     not in the emulator's certificate, and which this emulator build answers 404 to
#     regardless. So the real root cannot be applied here at all. See emulator/README.md.
#  2. No `prevent_destroy`. The real bucket has it; a fixture the suite destroys after
#     every run must not.
#
# Keep the resources in step with aws-infrastructure/state.tf. What this suite proves
# is that the emulator accepts this shape, not that the two files are identical --
# nothing here can catch them drifting apart.

terraform {
  required_version = ">= 1.10"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.100"
    }
  }
}

provider "aws" {
  region = var.region
}

variable "region" {
  type    = string
  default = "us-east-1"
}

variable "state_bucket_name" {
  type = string
}

variable "noncurrent_version_retention_days" {
  type    = number
  default = 90
}

resource "aws_s3_bucket" "tf_state" {
  bucket = var.state_bucket_name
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

output "state_bucket_name" {
  value = aws_s3_bucket.tf_state.id
}

output "state_bucket_arn" {
  value = aws_s3_bucket.tf_state.arn
}
