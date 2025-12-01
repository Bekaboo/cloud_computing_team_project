variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "team_name" {
  description = "Team name"
  type        = string
  default     = "NoodleHead"
}

variable "team_aws_id" {
  description = "Team AWS account ID"
  type        = string
  default     = "549291472022"
}

variable "project_tag" {
  description = "Project tag value"
  type        = string
  default     = "twitter-phase-3"
}

# Blockchain Service Variables
variable "blockchain_image" {
  description = "Blockchain service Docker image"
  type        = string
  default     = "549291472022.dkr.ecr.us-east-1.amazonaws.com/blockchain:latest"
}

variable "blockchain_cpu" {
  description = "CPU units for blockchain service"
  type        = number
  default     = 1024
}

variable "blockchain_memory" {
  description = "Memory for blockchain service in MB"
  type        = number
  default     = 2048
}

variable "blockchain_desired_count" {
  description = "Desired number of blockchain tasks"
  type        = number
  default     = 5
}

# RSA Environment Variables for Blockchain
variable "rsa_n" {
  description = "RSA N value"
  type        = string
  default     = "1561906343821"
}

variable "rsa_e" {
  description = "RSA E value"
  type        = string
  default     = "1097844002039"
}

variable "rsa_d" {
  description = "RSA D value"
  type        = string
  default     = "343710770439"
}

# QR Code Service Variables
variable "qrcode_image" {
  description = "QR Code service Docker image"
  type        = string
  default     = "549291472022.dkr.ecr.us-east-1.amazonaws.com/qrcode:latest"
}

variable "auth_image" {
  description = "Auth service Docker image"
  type        = string
  default     = "public.ecr.aws/cc619/cmucc-teamproject-auth-grpc:arm64"
}

variable "qrcode_cpu" {
  description = "CPU units for QR code service"
  type        = number
  default     = 1024
}

variable "qrcode_memory" {
  description = "Memory for QR code service in MB"
  type        = number
  default     = 2048
}

variable "qrcode_desired_count" {
  description = "Desired number of QR code tasks"
  type        = number
  default     = 10
}

# Twitter Service Variables
variable "twitter_image" {
  description = "Twitter service Docker image"
  type        = string
  default     = "549291472022.dkr.ecr.us-east-1.amazonaws.com/twitter:latest"
}

variable "twitter_cpu" {
  description = "CPU units for twitter service"
  type        = number
  default     = 4096
}

variable "twitter_memory" {
  description = "Memory for twitter service in MB"
  type        = number
  default     = 8192
}

variable "twitter_desired_count" {
  description = "Desired number of twitter tasks"
  type        = number
  default     = 1
}

# Database Configuration
variable "mysql_host" {
  description = "MySQL RDS endpoint"
  type        = string
}

variable "mysql_port" {
  description = "MySQL port"
  type        = string
  default     = "3306"
}

variable "mysql_database" {
  description = "MySQL database name"
  type        = string
  default     = "twitter"
}

variable "mysql_user" {
  description = "MySQL username"
  type        = string
  default     = "admin"
}

variable "mysql_password" {
  description = "MySQL password"
  type        = string
  sensitive   = true
}
