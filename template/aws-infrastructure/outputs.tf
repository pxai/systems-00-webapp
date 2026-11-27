output "state_bucket_name" {
  description = "Name of the Terraform state bucket."
  value       = aws_s3_bucket.tf_state.id
}

output "state_bucket_arn" {
  description = "ARN of the Terraform state bucket."
  value       = aws_s3_bucket.tf_state.arn
}

output "state_bucket_region" {
  description = "Region of the Terraform state bucket."
  value       = aws_s3_bucket.tf_state.region
}
