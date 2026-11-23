resource "aws_cloudfront_origin_access_control" "site" {
  name                              = "oac-arkcolabs.com.s3.amazonaws.com-mh8lsjj7jbx"
  description                       = "Created by CloudFront"
  origin_access_control_origin_type = "s3"
  signing_behavior                  = "always"
  signing_protocol                  = "sigv4"
  lifecycle { prevent_destroy = true }
}

resource "aws_cloudfront_distribution" "site" {
  enabled             = true
  aliases             = ["arkcolabs.com", "www.arkcolabs.com"]
  default_root_object = "index.html"
  price_class         = "PriceClass_All"
  http_version        = "http2"
  is_ipv6_enabled     = true
  retain_on_delete    = false # Preserve imported provider state; prevent_destroy guards deletion.
  wait_for_deployment = true
  tags                = { Name = "arkcolabs" }

  origin {
    domain_name              = "arkcolabs.com.s3.amazonaws.com"
    origin_id                = local.origin_id
    origin_access_control_id = aws_cloudfront_origin_access_control.site.id
    connection_attempts      = 3
    connection_timeout       = 10
    # With OAC, the provider represents the legacy empty S3OriginConfig as absent.
  }

  default_cache_behavior {
    target_origin_id       = local.origin_id
    viewer_protocol_policy = "redirect-to-https"
    allowed_methods        = ["GET", "HEAD"]
    cached_methods         = ["GET", "HEAD"]
    compress               = true
    # Preserve live settings for adoption only. Credential forwarding to S3,
    # caching and global SPA fallbacks need a later, explicit modification.
    cache_policy_id          = "658327ea-f89d-4fab-a63d-7e88639e58f6"
    origin_request_policy_id = "b689b0a8-53d0-40ab-baf2-68738e2966ac"
  }

  custom_error_response {
    error_code            = 403
    response_code         = 200
    response_page_path    = "/index.html"
    error_caching_min_ttl = 10
  }
  custom_error_response {
    error_code            = 404
    response_code         = 200
    response_page_path    = "/index.html"
    error_caching_min_ttl = 10
  }

  restrictions {
    geo_restriction { restriction_type = "none" }
  }
  viewer_certificate {
    acm_certificate_arn      = local.certificate_arn
    ssl_support_method       = "sni-only"
    minimum_protocol_version = "TLSv1.2_2021"
  }

  lifecycle { prevent_destroy = true }
}
