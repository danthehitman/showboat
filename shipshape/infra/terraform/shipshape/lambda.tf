resource "aws_cloudwatch_log_group" "lambda" {
  name              = "/aws/lambda/${local.name}"
  retention_in_days = 7
}

resource "aws_lambda_function" "api" {
  function_name                  = local.name
  role                           = aws_iam_role.lambda.arn
  runtime                        = "provided.al2023"
  handler                        = "bootstrap"
  architectures                  = ["x86_64"]
  filename                       = local.zip_path
  source_code_hash               = filebase64sha256(local.zip_path)
  memory_size                    = 256
  timeout                        = 10
  reserved_concurrent_executions = var.reserved_concurrency
  publish                        = false
  environment {
    variables = {
      SHIPSHAPE_BACKEND                   = "aws"
      SHIPSHAPE_ADMIN_EMAILS              = join(",", var.admin_emails)
      SHIPSHAPE_AUTH_TABLE                = aws_dynamodb_table.auth.name
      SHIPSHAPE_EMAIL_FROM                = local.email_from
      SHIPSHAPE_SES_IDENTITY              = local.ses_identity
      SHIPSHAPE_OTP_KEY_PARAMETER         = local.otp_key_parameter
      SHIPSHAPE_AUTH_REQUESTS_PER_MINUTE  = "30"
      AWS_IGNORE_CONFIGURED_ENDPOINT_URLS = "true"
    }
  }
  tracing_config { mode = "PassThrough" }
  logging_config {
    log_format            = "JSON"
    application_log_level = "INFO"
    system_log_level      = "WARN"
    log_group             = aws_cloudwatch_log_group.lambda.name
  }
  depends_on = [aws_iam_role_policy.lambda]
}
