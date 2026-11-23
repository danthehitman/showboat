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
  default_tags {
    tags = { Project = "shipshape", Environment = "dev", ManagedBy = "terraform", Owner = "dan" }
  }
}

data "aws_caller_identity" "current" {}
data "aws_route53_zone" "existing" {
  name         = "arkcolabs.com."
  private_zone = false
}
data "aws_acm_certificate" "existing" {
  domain      = "*.arkcolabs.com"
  statuses    = ["ISSUED"]
  types       = ["AMAZON_ISSUED"]
  most_recent = true
}
