terraform {
  required_version = ">= 1.5.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = var.aws_region
}

variable "aws_region" {
  type    = string
  default = "ap-southeast-1"
}

variable "environment" {
  type    = string
  default = "dev"
}

variable "project" {
  type    = string
  default = "gearhound"
}

variable "db_username" {
  type    = string
  default = "gearhound"
}

variable "db_password" {
  type      = string
  sensitive = true
}

variable "firebase_project_id" {
  type    = string
  default = "gearhound-a73a1"
}

variable "lambda_zip_path" {
  type        = string
  description = "Path to the packaged Go Lambda zip"
  default     = "../../../services/api/bin/bootstrap.zip"
}

locals {
  name_prefix = "${var.project}-${var.environment}"
}

module "vpc" {
  source      = "../../modules/vpc"
  name_prefix = local.name_prefix
}

module "s3" {
  source      = "../../modules/s3"
  name_prefix = local.name_prefix
}

module "aurora" {
  source         = "../../modules/aurora"
  name_prefix    = local.name_prefix
  vpc_id         = module.vpc.vpc_id
  subnet_ids     = module.vpc.public_subnet_ids
  db_username    = var.db_username
  db_password    = var.db_password
  publicly_accessible = true
}

module "api" {
  source              = "../../modules/api"
  name_prefix         = local.name_prefix
  lambda_zip_path     = var.lambda_zip_path
  database_url        = module.aurora.database_url
  firebase_project_id = var.firebase_project_id
  media_bucket        = module.s3.media_bucket_name
  aws_region          = var.aws_region
}

output "api_endpoint" {
  value = module.api.api_endpoint
}

output "media_bucket" {
  value = module.s3.media_bucket_name
}

output "aurora_endpoint" {
  value = module.aurora.cluster_endpoint
}

output "database_secret_arn" {
  value = module.aurora.database_secret_arn
}
