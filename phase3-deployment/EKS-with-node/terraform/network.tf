# Get EKS VPC
data "aws_vpc" "eks" {
  tags = {
    "alpha.eksctl.io/cluster-name" = var.cluster_name
  }
}

# Get private subnets
data "aws_subnets" "private" {
  filter {
    name   = "vpc-id"
    values = [data.aws_vpc.eks.id]
  }
  
  tags = {
    "kubernetes.io/role/internal-elb" = "1"
  }
}

# Get specific subnet in us-east-1a
data "aws_subnet" "primary" {
  filter {
    name   = "vpc-id"
    values = [data.aws_vpc.eks.id]
  }
  
  filter {
    name   = "availability-zone"
    values = ["us-east-1a"]
  }
  
  tags = {
    "kubernetes.io/role/internal-elb" = "1"
  }
}