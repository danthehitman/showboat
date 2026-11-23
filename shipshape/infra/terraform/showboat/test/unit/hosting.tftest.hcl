mock_provider "aws" {}

run "preserve_adoption_baseline" {
  command = plan

  # Imports are explicitly overridden: tests never read or adopt AWS resources.
  override_resource {
    target          = aws_s3_bucket.site
    override_during = plan
    values          = { id = "arkcolabs.com" }
  }
  override_resource {
    target          = aws_s3_bucket_public_access_block.site
    override_during = plan
    values          = { id = "arkcolabs.com" }
  }
  override_resource {
    target          = aws_s3_bucket_ownership_controls.site
    override_during = plan
    values          = { id = "arkcolabs.com" }
  }
  override_resource {
    target          = aws_s3_bucket_server_side_encryption_configuration.site
    override_during = plan
    values          = { id = "arkcolabs.com" }
  }
  override_resource {
    target          = aws_s3_bucket_versioning.site
    override_during = plan
    values          = { id = "arkcolabs.com" }
  }
  override_resource {
    target          = aws_s3_bucket_policy.site
    override_during = plan
    values          = { id = "arkcolabs.com" }
  }
  override_resource {
    target          = aws_cloudfront_origin_access_control.site
    override_during = plan
    values          = { id = "E245K5EB32RQ86" }
  }
  override_resource {
    target          = aws_cloudfront_distribution.site
    override_during = plan
    values          = { id = "E29RTBON404Z16" }
  }

  assert {
    condition     = aws_s3_bucket.site.bucket == "arkcolabs.com" && !aws_s3_bucket.site.force_destroy
    error_message = "Adopt only the existing static bucket; never force-delete its contents."
  }
  assert {
    condition = (
      aws_s3_bucket_public_access_block.site.block_public_acls &&
      aws_s3_bucket_public_access_block.site.ignore_public_acls &&
      aws_s3_bucket_public_access_block.site.block_public_policy &&
      aws_s3_bucket_public_access_block.site.restrict_public_buckets
    )
    error_message = "The static bucket must remain private."
  }
  assert {
    condition     = aws_s3_bucket_versioning.site.versioning_configuration[0].status == "Disabled"
    error_message = "Versioning changes require a separate plan, not adoption."
  }
  assert {
    condition = (
      aws_cloudfront_distribution.site.aliases == toset(["arkcolabs.com", "www.arkcolabs.com"]) &&
      aws_cloudfront_distribution.site.tags == tomap({ Name = "arkcolabs" }) &&
      length(aws_cloudfront_distribution.site.origin) == 1 &&
      length(aws_cloudfront_distribution.site.ordered_cache_behavior) == 0
    )
    error_message = "Preserve existing aliases, tags and single-origin routing during adoption."
  }
  assert {
    condition = (
      aws_cloudfront_distribution.site.default_cache_behavior[0].viewer_protocol_policy == "redirect-to-https" &&
      aws_cloudfront_distribution.site.default_cache_behavior[0].cache_policy_id == "658327ea-f89d-4fab-a63d-7e88639e58f6" &&
      aws_cloudfront_distribution.site.default_cache_behavior[0].origin_request_policy_id == "b689b0a8-53d0-40ab-baf2-68738e2966ac" &&
      length(aws_cloudfront_distribution.site.custom_error_response) == 2
    )
    error_message = "Do not combine cache/forwarding/error-fallback redesign with import."
  }
  assert {
    condition = (
      aws_cloudfront_distribution.site.viewer_certificate[0].acm_certificate_arn == "arn:aws:acm:us-east-1:961720441535:certificate/af445fd1-5315-4d76-be31-7bd7a6077465" &&
      aws_cloudfront_distribution.site.viewer_certificate[0].minimum_protocol_version == "TLSv1.2_2021" &&
      aws_cloudfront_origin_access_control.site.signing_behavior == "always" &&
      !aws_cloudfront_distribution.site.retain_on_delete
    )
    error_message = "Keep the existing certificate, TLS, OAC signing and imported provider settings. Deletion is guarded by prevent_destroy."
  }
}
