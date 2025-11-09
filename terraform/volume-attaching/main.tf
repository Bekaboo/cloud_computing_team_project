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

# Attach volumes to worker nodes
resource "aws_volume_attachment" "worker_attachments" {
  for_each = var.worker_nodes

  device_name = "/dev/sdf"
  volume_id   = aws_ebs_volume.worker_volumes[each.key].id
  instance_id = each.value.instance_id

  # Force detach on deletion if necessary
  force_detach = true
}
