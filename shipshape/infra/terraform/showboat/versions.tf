terraform {
  required_version = ">= 1.10.0, < 2.0.0"
  required_providers {
    aws = { source = "hashicorp/aws", version = "~> 6.0" }
  }
}

provider "aws" {
  region              = "us-east-1"
  profile             = var.aws_profile
  allowed_account_ids = ["961720441535"]
  # Adoption must preserve existing tags. Add standard project/owner tags in a
  # separately reviewed modification, not hidden inside an import-only plan.
}

variable "aws_profile" {
  type    = string
  default = "arkcolabs"
}

locals {
  bucket_name     = "arkcolabs.com"
  distribution_id = "E29RTBON404Z16"
  origin_id       = "arkcolabs.com.s3.amazonaws.com-mh8lk4eumia"
  certificate_arn = "arn:aws:acm:us-east-1:961720441535:certificate/af445fd1-5315-4d76-be31-7bd7a6077465"
}
