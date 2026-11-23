resource "aws_iam_role" "lambda" {
  name = "${local.name}-lambda"
  assume_role_policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Action = "sts:AssumeRole", Principal = { Service = "lambda.amazonaws.com" } }]
  })
}

resource "aws_iam_role_policy" "lambda" {
  name = "${local.name}-runtime"
  role = aws_iam_role.lambda.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid = "AuthTable", Effect = "Allow"
        # DynamoDB transactions authorize the underlying item actions.
        Action   = ["dynamodb:DescribeTable", "dynamodb:GetItem", "dynamodb:PutItem", "dynamodb:DeleteItem"]
        Resource = aws_dynamodb_table.auth.arn
      },
      {
        # Domain-only scope failed a controlled real send after waiting for IAM.
        # Restore known-working account/regional identities; keep sender pinned.
        # Evidence and remaining uncertainty: shipshape/docs/aws-ses-experiment.md.
        # Recipients deliberately are not pinned: users are DynamoDB records
        # edited outside Terraform, and IAM cannot follow that list.
        # While SES is in sandbox mode, SES itself only delivers to verified
        # recipients. Revisit with a replacement control before leaving the sandbox.
        Sid      = "SendOTPFromPinnedSender", Effect = "Allow", Action = "ses:SendEmail"
        Resource = "arn:aws:ses:${local.region}:${local.account_id}:identity/*"
        Condition = {
          StringEquals = { "ses:FromAddress" = local.email_from }
        }
      },
      {
        Sid       = "VerifySenderAtStartup", Effect = "Allow"
        Action    = "ses:GetIdentityVerificationAttributes", Resource = "*"
        Condition = { StringEquals = { "aws:RequestedRegion" = local.region } }
      },
      {
        Sid = "ReadOnlyOTPKey", Effect = "Allow", Action = "ssm:GetParameter", Resource = local.parameter_arn
      },
      {
        Sid = "DecryptOnlyOTPParameter", Effect = "Allow", Action = "kms:Decrypt", Resource = "*"
        Condition = { StringEquals = {
          "kms:ViaService"                      = "ssm.${local.region}.amazonaws.com"
          "kms:EncryptionContext:PARAMETER_ARN" = local.parameter_arn
        } }
      },
      {
        Sid      = "WriteFunctionLogs", Effect = "Allow"
        Action   = ["logs:CreateLogStream", "logs:PutLogEvents"]
        Resource = "${aws_cloudwatch_log_group.lambda.arn}:*"
      }
    ]
  })
}
