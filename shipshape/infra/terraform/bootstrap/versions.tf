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
    tags = { Project = "showboat", Environment = "shared", ManagedBy = "terraform", Owner = "dan" }
  }
}

variable "aws_profile" {
  type    = string
  default = "arkcolabs"
}
