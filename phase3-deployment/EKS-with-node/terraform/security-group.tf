resource "aws_security_group" "rds" {
  name_prefix = "twitter-phase3-rds-"
  vpc_id      = data.aws_vpc.eks.id
  description = "Security group for RDS MySQL"

  ingress {
    from_port   = 3306
    to_port     = 3306
    protocol    = "tcp"
    cidr_blocks = [data.aws_vpc.eks.cidr_block]
    description = "MySQL from VPC"
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
    description = "Allow all outbound"
  }

  tags = {
    Name = "twitter-phase3-rds-sg"
  }
}