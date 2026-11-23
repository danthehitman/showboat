resource "aws_dynamodb_table" "auth" {
  name                        = "${local.name}-auth"
  billing_mode                = "PAY_PER_REQUEST"
  hash_key                    = "pk"
  deletion_protection_enabled = true
  attribute {
    name = "pk"
    type = "S"
  }
  ttl {
    attribute_name = "ttl"
    enabled        = true
  }
  # Default AWS-owned encryption at rest; no separate customer-managed KMS key.
  # Auth-only dev data is disposable; PITR is deliberately off to minimize cost.
  point_in_time_recovery { enabled = false }
  lifecycle { prevent_destroy = true }
}

# The HMAC key is deliberately NOT an aws_ssm_parameter or random_password
# resource: those would store the raw value in Terraform state. A separate,
# explicit one-time command creates the SecureString without printing its value.
