variable "aws_region" {
  description = "AWS region for the Product Security API deployment"
  type = string
  default = "us-east-1"
}

variable "project-name" {
  description = "Project identifier"
  type = string
  default = "product-security-api"
}

variable "vpc_id" {
  description = "Target VPC ID"
  type = string
  default = "vpc-012345678acbdef0"
}

