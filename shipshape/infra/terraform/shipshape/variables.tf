variable "aws_profile" {
  type    = string
  default = "arkcolabs"
}

variable "lambda_zip_path" {
  description = "Optional absolute path to the reviewed Linux/amd64 Lambda ZIP."
  type        = string
  default     = null
}

variable "admin_emails" {
  description = "Permanent administrators (break-glass). They sign in without a user record, so a bad table edit or outage cannot lock them out. Everyone else is a USER# item in the auth table, managed outside Terraform."
  type        = list(string)
  default     = ["danthehitman@gmail.com"]
  validation {
    condition     = length(var.admin_emails) > 0 && alltrue([for email in var.admin_emails : can(regex("^[^@[:space:]]+@[^@[:space:]]+\\.[^@[:space:]]+$", email)) && email == lower(trimspace(email))])
    error_message = "Provide at least one lowercase email address without surrounding whitespace."
  }
}

variable "reserved_concurrency" {
  type    = number
  default = 2
  validation {
    condition     = var.reserved_concurrency >= 1 && var.reserved_concurrency <= 5 && floor(var.reserved_concurrency) == var.reserved_concurrency
    error_message = "Keep reserved concurrency between 1 and 5 for this development stack."
  }
}

variable "monthly_budget_usd" {
  description = "Account-wide email alert, not a spending cap; includes existing resources."
  type        = number
  default     = 5
  validation {
    condition     = var.monthly_budget_usd > 0
    error_message = "The monthly alert threshold must be positive."
  }
}

locals {
  name              = "shipshape-dev"
  account_id        = data.aws_caller_identity.current.account_id
  region            = "us-east-1"
  api_domain        = "shipshape-api.arkcolabs.com"
  ses_identity      = "arkcolabs.com"
  email_from        = "no-reply@arkcolabs.com"
  otp_key_parameter = "/showboat/shipshape/dev/otp-hmac-key"
  parameter_arn     = "arn:aws:ssm:${local.region}:${local.account_id}:parameter${local.otp_key_parameter}"
  zip_path          = var.lambda_zip_path != null ? var.lambda_zip_path : "${path.module}/../../../api/bin/lambda/function.zip"
}
