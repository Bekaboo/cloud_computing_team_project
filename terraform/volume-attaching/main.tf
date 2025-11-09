terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = "us-east-1"
}

# Create EBS volumes for worker nodes
resource "aws_ebs_volume" "worker_volumes" {
  for_each = var.worker_nodes

  availability_zone = each.value.availability_zone
  snapshot_id       = var.snapshot_id
  size              = var.volume_size
  type              = "gp2"

  tags = {
    Name    = "worker-volume-${each.key}"
    project = "twitter-phase-2"
  }
}
