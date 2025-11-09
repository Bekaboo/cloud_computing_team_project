variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "instance_type" {
  description = "EC2 instance type"
  type        = string
  default     = "m6g.large"
}

variable "root_volume_size" {
  description = "Root volume size in GB"
  type        = number
  default     = 50
}

variable "ebs_volume_size" {
  description = "EBS volume size in GB"
  type        = number
  default     = 20
}

variable "snapshot_id" {
  description = "EBS snapshot ID to restore from"
  type        = string
  default     = "snap-0ade56f823ac5a05b"
}

variable "project_tag" {
  description = "Project tag"
  type        = string
  default     = "twitter-phase-2"
}

variable "key_name" {
  description = "SSH key pair name"
  type        = string
  default     = "noodlehead-phase1"
}
