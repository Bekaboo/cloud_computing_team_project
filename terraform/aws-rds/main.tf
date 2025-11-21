terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "6.21.0"
    }
  }
}

provider "aws" {
  region = var.aws_region
}

data "aws_vpc" "default" {
  default = true
}

data "aws_subnets" "default" {
  filter {
    name   = "vpc-id"
    values = [data.aws_vpc.default.id]
  }
}

data "aws_subnet" "default_az" {
  filter {
    name   = "vpc-id"
    values = [data.aws_vpc.default.id]
  }
  filter {
    name   = "availability-zone"
    values = ["us-east-1a"]
  }
}

resource "aws_secretsmanager_secret" "rds_credentials" {
  name                    = "rds-twitter-denormalized-credentials-${formatdate("YYYYMMDDhhmmss", timestamp())}"
  recovery_window_in_days = 0

  tags = {
    Name    = "rds-twitter-denormalized-credentials"
    Project = var.project_tag
  }

  lifecycle {
    ignore_changes = [name]
  }
}

resource "aws_secretsmanager_secret_version" "rds_credentials" {
  secret_id = aws_secretsmanager_secret.rds_credentials.id
  secret_string = jsonencode({
    username = var.db_username
    password = var.db_password
    engine   = "mysql"
    host     = aws_db_instance.twitter_denormalized.address
    port     = aws_db_instance.twitter_denormalized.port
    dbname   = aws_db_instance.twitter_denormalized.db_name
  })
}

resource "aws_security_group" "rds" {
  name        = "twitter-denormalized-rds-sg"
  description = "Security group for RDS MySQL instance"
  vpc_id      = data.aws_vpc.default.id

  ingress {
    from_port       = 3306
    to_port         = 3306
    protocol        = "tcp"
    security_groups = [aws_security_group.bastion.id]
    description     = "MySQL access from bastion"
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = {
    Name    = "twitter-denormalized-rds-sg"
    Project = var.project_tag
  }
}

resource "aws_db_subnet_group" "default" {
  name       = "twitter-denormalized-subnet-group"
  subnet_ids = data.aws_subnets.default.ids

  tags = {
    Name    = "twitter-denormalized-subnet-group"
    Project = var.project_tag
  }
}

resource "aws_db_instance" "twitter_denormalized" {
  identifier     = var.db_instance_name
  engine         = "mysql"
  engine_version = var.engine_version

  instance_class    = var.instance_class
  allocated_storage = var.allocated_storage
  storage_type      = var.storage_type
  storage_encrypted = true

  # restore from snapshot
  snapshot_identifier = var.snapshot_identifier

  # db_name  = "twitter"
  username = var.db_username
  password = var.db_password

  db_subnet_group_name   = aws_db_subnet_group.default.name
  vpc_security_group_ids = [aws_security_group.rds.id]
  publicly_accessible    = false

  availability_zone       = "us-east-1a"
  multi_az                = false
  backup_retention_period = 7
  skip_final_snapshot     = true

  enabled_cloudwatch_logs_exports = []
  monitoring_interval             = 0

  tags = {
    Name        = var.db_instance_name
    Environment = "production"
    Project     = var.project_tag
  }
}
