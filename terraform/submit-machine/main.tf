# Provides an On-Demand EC2 instance resource with the student image,
# along with the Security Group
#
# Usage:
# Configure the credentials first with `aws configure`
# Create a file named `terraform.tfvars` and set the values of the variables defined at `variables.tf`
#
# terraform init      Initialize a Terraform working directory
# terraform validate  Validates the Terraform files
# terraform fmt       Rewrites config files to a canonical format
# terraform plan      Generate and show an execution plan
# terraform apply     Builds or changes infrastructure
# terraform destroy   Destroy Terraform-managed infrastructure

provider "aws" {
  region = var.region
}

locals {
  common_tags = {
    Name    = "NoodleHead Submitting Machine"
    project = var.project_tag
  }
}

resource "aws_default_vpc" "default" {
  tags = local.common_tags
}

resource "aws_security_group" "student_ami_sg" {
  # inbound internet access
  ingress {
    from_port = 22
    to_port   = 22
    protocol  = "tcp"

    cidr_blocks = [
      "0.0.0.0/0",
    ]
  }

  ingress {
    from_port = 80
    to_port   = 80
    protocol  = "tcp"

    cidr_blocks = [
      "0.0.0.0/0",
    ]
  }

  # outbound internet access
  # allowed: any traffic from anywhere
  egress {
    from_port = 0
    to_port   = 0
    protocol  = "-1"

    cidr_blocks = [
      "0.0.0.0/0",
    ]
  }

  tags = local.common_tags
}

resource "aws_instance" "student_on_demand_instance" {
  ami           = var.ami_id
  instance_type = var.instance_type
  key_name      = var.key_name

  security_groups = [
    aws_security_group.student_ami_sg.name,
  ]

  tags = local.common_tags
  root_block_device {
    volume_type           = "gp2"
    volume_size           = 8
    delete_on_termination = true
    tags                  = local.common_tags
  }

  user_data = <<-EOF
              #!/bin/bash
              cd /home/ubuntu
              wget https://clouddeveloper.blob.core.windows.net/f25-cloud-developer/team-project/submitter/submitter
              chmod +x submitter

              # Add environment variables to bashrc
              echo 'export SUBMISSION_USERNAME="${var.submission_username}"' >> /home/ubuntu/.bashrc
              echo 'export SUBMISSION_PASSWORD="${var.submission_password}"' >> /home/ubuntu/.bashrc
              chown ubuntu:ubuntu /home/ubuntu/.bashrc
              EOF
}
