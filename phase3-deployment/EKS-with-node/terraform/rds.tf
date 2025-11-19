# RDS Subnet Group
resource "aws_db_subnet_group" "main" {
  name       = "twitter-phase3-db-subnet"
  subnet_ids = data.aws_subnets.private.ids
  
  tags = {
    Name = "twitter-phase3-db-subnet-group"
  }
}

# RDS Parameter Group
resource "aws_db_parameter_group" "optimized" {
  name   = "twitter-phase3-mysql-params"
  family = "mysql8.0"
  
  parameter {
    name  = "max_connections"
    value = "500"
  }
  
  parameter {
    name  = "innodb_buffer_pool_size"
    value = "{DBInstanceClassMemory*3/4}"
  }
  
  parameter {
    name  = "innodb_io_capacity"
    value = "2000"
  }
  
  parameter {
    name  = "innodb_io_capacity_max"
    value = "3000"
  }
  
  tags = {
    Name = "twitter-phase3-mysql-params"
  }
}

# RDS MySQL Instance
resource "aws_db_instance" "mysql" {
  identifier     = "twitter-phase3-mysql"
  
  # Engine
  engine         = "mysql"
  engine_version = "8.0.35"
  
  # Instance
  instance_class = "db.m6g.xlarge"  # 4 vCPU, 16GB RAM
  
  # Storage
  allocated_storage     = 200
  storage_type         = "gp3"
  storage_encrypted    = false
  iops                 = 3000
  
  # Database
  db_name  = var.rds_snapshot_id == "" ? "twitter_db" : null
  username = var.rds_snapshot_id == "" ? "admin" : null
  password = var.rds_snapshot_id == "" ? var.db_password : null
  
  # Restore from snapshot if provided
  snapshot_identifier = var.rds_snapshot_id != "" ? var.rds_snapshot_id : null
  
  # Network
  db_subnet_group_name   = aws_db_subnet_group.main.name
  vpc_security_group_ids = [aws_security_group.rds.id]
  publicly_accessible    = false
  availability_zone      = data.aws_subnet.primary.availability_zone
  
  # Parameters
  parameter_group_name = aws_db_parameter_group.optimized.name
  
  # Backup
  backup_retention_period = 1
  backup_window          = "03:00-04:00"
  maintenance_window     = "sun:04:00-sun:05:00"
  
  # Options
  multi_az               = false
  skip_final_snapshot    = true
  deletion_protection    = false
  
  # Performance Insights
  performance_insights_enabled = false
  
  tags = {
    Name = "twitter-phase3-mysql"
  }
}
