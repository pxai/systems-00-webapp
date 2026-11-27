variable "project" {
  description = "Project name, used as a prefix for resource names."
  type        = string
  default     = "example"
}

variable "region" {
  description = "AWS region hosting the state bucket."
  type        = string
  default     = "eu-west-1"
}

variable "state_bucket_name" {
  description = "Name of the Terraform state bucket. Must be globally unique."
  type        = string
}

variable "noncurrent_version_retention_days" {
  description = "Days to keep noncurrent state file versions before expiring them."
  type        = number
  default     = 90
}
