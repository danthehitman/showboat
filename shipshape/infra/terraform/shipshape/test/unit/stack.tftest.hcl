mock_provider "aws" {
  mock_data "aws_caller_identity" {
    defaults = { account_id = "961720441535" }
  }
  mock_data "aws_route53_zone" {
    defaults = { zone_id = "ZEXISTING" }
  }
  mock_data "aws_acm_certificate" {
    defaults = { arn = "arn:aws:acm:us-east-1:961720441535:certificate/existing" }
  }
}

variables {
  lambda_zip_path = "test/unit/fixtures/placeholder.txt"
}

run "safe_low_cost_dev_defaults" {
  command = plan

  assert {
    condition     = aws_dynamodb_table.auth.billing_mode == "PAY_PER_REQUEST" && aws_dynamodb_table.auth.deletion_protection_enabled
    error_message = "Auth storage must be on-demand and deletion protected."
  }
  assert {
    condition     = aws_dynamodb_table.auth.ttl[0].enabled && aws_dynamodb_table.auth.ttl[0].attribute_name == "ttl"
    error_message = "Auth state cleanup requires TTL."
  }
  assert {
    condition     = aws_lambda_function.api.runtime == "provided.al2023" && aws_lambda_function.api.memory_size == 256 && aws_lambda_function.api.reserved_concurrent_executions == 2
    error_message = "Keep reviewed runtime, memory, and concurrency defaults."
  }
  assert {
    condition     = aws_lambda_function.api.environment[0].variables.SHIPSHAPE_BACKEND == "aws" && !contains(keys(aws_lambda_function.api.environment[0].variables), "SHIPSHAPE_OTP_KEY") && !contains(keys(aws_lambda_function.api.environment[0].variables), "SHIPSHAPE_DEV")
    error_message = "Cloud runtime must not enable dev mode or embed the OTP key."
  }
  assert {
    condition     = aws_lambda_function.api.environment[0].variables.SHIPSHAPE_ADMIN_EMAILS == "danthehitman@gmail.com" && aws_lambda_function.api.environment[0].variables.AWS_IGNORE_CONFIGURED_ENDPOINT_URLS == "true"
    error_message = "Preserve the single-user allowlist and real-service endpoint guard."
  }
  assert {
    condition     = aws_cloudwatch_log_group.lambda.retention_in_days == 7 && aws_cloudwatch_log_group.api.retention_in_days == 7
    error_message = "Logs need bounded retention."
  }
  assert {
    condition     = aws_apigatewayv2_stage.default.default_route_settings[0].throttling_rate_limit == 2 && aws_apigatewayv2_integration.lambda.payload_format_version == "2.0"
    error_message = "Preserve API throttling and event shape."
  }
  assert {
    condition     = aws_route53_record.api.name == "shipshape-api.arkcolabs.com" && aws_route53_record.api.zone_id == "ZEXISTING" && !aws_route53_record.api.allow_overwrite
    error_message = "Only the new Shipshape record belongs to this stack."
  }
  assert {
    condition     = aws_budgets_budget.account.limit_amount == "5" && aws_budgets_budget.account.time_unit == "MONTHLY"
    error_message = "Preserve the proposed account-wide monthly alert."
  }
}

run "bounded_ses_send_permission" {
  command = plan

  # Resolve computed values so the inline JSON policy can be inspected at plan.
  override_resource {
    target          = aws_dynamodb_table.auth
    override_during = plan
    values          = { arn = "arn:aws:dynamodb:us-east-1:961720441535:table/shipshape-dev-auth" }
  }
  override_resource {
    target          = aws_cloudwatch_log_group.lambda
    override_during = plan
    values          = { arn = "arn:aws:logs:us-east-1:961720441535:log-group:/aws/lambda/shipshape-dev" }
  }

  assert {
    condition = length([
      for statement in jsondecode(aws_iam_role_policy.lambda.policy).Statement : statement
      if statement.Sid == "SendOTPFromPinnedSender" &&
      statement.Effect == "Allow" &&
      statement.Action == "ses:SendEmail" &&
      statement.Resource == "arn:aws:ses:us-east-1:961720441535:identity/*" &&
      statement.Condition == { StringEquals = { "ses:FromAddress" = "no-reply@arkcolabs.com" } }
    ]) == 1
    error_message = "SES sending must allow account/regional identities, pin the exact sender, and not couple recipients to Terraform."
  }
  assert {
    condition = length([
      for statement in jsondecode(aws_iam_role_policy.lambda.policy).Statement : statement
      if startswith(statement.Sid, "Send")
    ]) == 1
    error_message = "Do not add other SES sending grants (raw, templated or wildcard actions)."
  }
}

run "reject_non_normalized_email" {
  command = plan
  variables { admin_emails = ["Dan@Example.com"] }
  expect_failures = [var.admin_emails]
}

run "reject_excessive_concurrency" {
  command = plan
  variables { reserved_concurrency = 100 }
  expect_failures = [var.reserved_concurrency]
}
