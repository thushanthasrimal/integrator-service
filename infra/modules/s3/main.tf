variable "name_prefix" {
  type = string
}

resource "aws_s3_bucket" "media" {
  bucket = "${var.name_prefix}-media"
  tags = {
    Name = "${var.name_prefix}-media"
  }
}

resource "aws_s3_bucket_public_access_block" "media" {
  bucket                  = aws_s3_bucket.media.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_cors_configuration" "media" {
  bucket = aws_s3_bucket.media.id

  cors_rule {
    allowed_headers = ["*"]
    allowed_methods = ["GET", "PUT", "HEAD"]
    allowed_origins = ["*"]
    expose_headers  = ["ETag", "Content-Type"]
    max_age_seconds = 3000
  }
}

resource "aws_s3_bucket" "documents" {
  bucket = "${var.name_prefix}-documents"
  tags = {
    Name = "${var.name_prefix}-documents"
  }
}

resource "aws_s3_bucket_public_access_block" "documents" {
  bucket                  = aws_s3_bucket.documents.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

output "media_bucket_name" {
  value = aws_s3_bucket.media.bucket
}

output "documents_bucket_name" {
  value = aws_s3_bucket.documents.bucket
}
