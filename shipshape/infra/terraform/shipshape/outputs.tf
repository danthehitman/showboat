output "api_url" { value = "https://${local.api_domain}" }
output "gateway_url" { value = aws_apigatewayv2_api.api.api_endpoint }
output "lambda_function" { value = aws_lambda_function.api.function_name }
output "auth_table" { value = aws_dynamodb_table.auth.name }
output "otp_key_parameter_name" {
  description = "Name only, never the key value. Create explicitly before deploying."
  value       = local.otp_key_parameter
}
