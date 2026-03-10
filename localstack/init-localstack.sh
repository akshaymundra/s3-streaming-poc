#!/bin/sh
set -e

endpoint="${AWS_ENDPOINT_URL:-http://localstack:4566}"
region="${AWS_DEFAULT_REGION:-ap-south-1}"

# Create bucket only when missing. S3 requires special handling for us-east-1:
# do not send LocationConstraint for that region.
if ! aws --endpoint-url="$endpoint" --region "$region" s3api head-bucket --bucket "$BUCKET_NAME" >/dev/null 2>&1; then
  if [ "$region" = "us-east-1" ]; then
    aws --endpoint-url="$endpoint" --region "$region" s3api create-bucket --bucket "$BUCKET_NAME"
  else
    aws --endpoint-url="$endpoint" --region "$region" s3api create-bucket --bucket "$BUCKET_NAME" --create-bucket-configuration LocationConstraint="$region"
  fi
fi

# Keep bucket private and block all public access.
aws --endpoint-url="$endpoint" --region "$region" s3api put-public-access-block --bucket "$BUCKET_NAME" --public-access-block-configuration BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=true,RestrictPublicBuckets=true
aws --endpoint-url="$endpoint" --region "$region" s3api put-bucket-acl --bucket "$BUCKET_NAME" --acl private
