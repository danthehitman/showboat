# Declarative imports: planning reads existing resources; only an explicitly
# approved apply writes their ownership into this root's remote state.
import {
  to = aws_s3_bucket.site
  id = "arkcolabs.com"
}
import {
  to = aws_s3_bucket_public_access_block.site
  id = "arkcolabs.com"
}
import {
  to = aws_s3_bucket_ownership_controls.site
  id = "arkcolabs.com"
}
import {
  to = aws_s3_bucket_server_side_encryption_configuration.site
  id = "arkcolabs.com"
}
import {
  to = aws_s3_bucket_versioning.site
  id = "arkcolabs.com"
}
import {
  to = aws_s3_bucket_policy.site
  id = "arkcolabs.com"
}
import {
  to = aws_cloudfront_origin_access_control.site
  id = "E245K5EB32RQ86"
}
import {
  to = aws_cloudfront_distribution.site
  id = "E29RTBON404Z16"
}
