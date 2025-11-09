terraform {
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

resource "aws_security_group" "twitter_sg" {
  name        = "twitter-phase-2-sg"
  description = "Security group for twitter instance"

  ingress {
    from_port   = 22
    to_port     = 22
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  ingress {
    from_port   = 80
    to_port     = 80
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = {
    project = var.project_tag
  }
}

resource "aws_instance" "twitter_instance" {
  ami                    = "ami-01b9f1e7dc427266e"
  instance_type          = var.instance_type
  key_name               = var.key_name
  vpc_security_group_ids = [aws_security_group.twitter_sg.id]

  root_block_device {
    volume_type = "gp2"
    volume_size = var.root_volume_size
    tags = {
      project = var.project_tag
    }
  }

  user_data = file("${path.module}/setup.sh")

  tags = {
    project = var.project_tag
    Name    = "${var.project_tag}-instance"
  }
}

resource "aws_ebs_volume" "twitter_volume" {
  availability_zone = aws_instance.twitter_instance.availability_zone
  snapshot_id       = var.snapshot_id
  size              = var.ebs_volume_size
  type              = "gp2"

  tags = {
    project = var.project_tag
    Name    = "${var.project_tag}-volume"
  }
}

resource "aws_volume_attachment" "twitter_attachment" {
  device_name = "/dev/sdf"
  volume_id   = aws_ebs_volume.twitter_volume.id
  instance_id = aws_instance.twitter_instance.id
}
