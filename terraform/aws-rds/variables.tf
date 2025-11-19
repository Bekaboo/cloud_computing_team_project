variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "project_tag" {
  description = "Project tag for all resources"
  type        = string
  default     = "twitter-phase-3"
}

variable "db_instance_name" {
  description = "RDS instance identifier"
  type        = string
  default     = "twitter-denormalized"
}

variable "db_username" {
  description = "Master username for RDS"
  type        = string
  default     = "admin"
}

variable "db_password" {
  description = "Master password for RDS"
  type        = string
}

variable "engine_version" {
  description = "MySQL engine version"
  type        = string
  default     = "8.0.43"
}

variable "instance_class" {
  description = "RDS instance class"
  type        = string
  default     = "db.m6g.xlarge"
}

variable "allocated_storage" {
  description = "Allocated storage in GB"
  type        = number
  default     = 160
}

variable "storage_type" {
  description = "Storage type"
  type        = string
  default     = "gp3"
}

variable "bastion_ami" {
  description = "AMI for bastion host"
  type        = string
  default     = "ami-026fccd88446aa0bf"
}

variable "bastion_instance_type" {
  description = "EC2 instance type for bastion"
  type        = string
  default     = "m6g.xlarge"
}

variable "key_name" {
  description = "Name of the SSH key pair"
  type        = string
  default     = "noodlehead-phase1"
}

variable "snapshot_identifier" {
  description = "RDS snapshot identifier to restore from"
  type        = string
  default     = "twitter-denormalized-uncompressed"
}
