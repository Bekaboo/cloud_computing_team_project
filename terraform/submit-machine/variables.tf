variable "region" {
  default = "us-east-1"
}

# instance type
variable "instance_type" {
  default = "t4g.nano"
}

# ami id
variable "ami_id" {
  default = "ami-026fccd88446aa0bf"
}

# Update "project_tag" to match the tagging requirement of the ongoing project
variable "project_tag" {
  default = "twitter-phase-3"
}

# Update "key_name" with the key pair name for SSH connection
# Note: it is NOT the path of the pem file
# you can find it in https://console.aws.amazon.com/ec2/v2/home?region=us-east-1#KeyPairs:sort=keyName
variable "key_name" {
  default = "noodlehead-phase1"
}

# Submission credentials
variable "submission_username" {
  sensitive = true
}

variable "submission_password" {
  sensitive = true
}
