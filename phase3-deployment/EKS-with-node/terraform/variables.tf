variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "cluster_name" {
  description = "EKS cluster name"
  type        = string
  default     = "twitter-phase3-cluster"
}

variable "db_password" {
  description = "RDS MySQL password"
  type        = string
  sensitive   = true
  default     = "dbroot"
}

variable "rds_snapshot_id" {
  description = "RDS snapshot ID to restore from"
  type        = string
  default     = ""  # Leave empty if creating new DB
}