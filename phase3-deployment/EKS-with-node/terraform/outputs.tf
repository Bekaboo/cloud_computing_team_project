output "rds_endpoint" {
  value       = aws_db_instance.mysql.endpoint
  description = "RDS MySQL endpoint"
}

output "rds_port" {
  value       = aws_db_instance.mysql.port
  description = "RDS MySQL port"
}

output "rds_database" {
  value       = aws_db_instance.mysql.db_name
  description = "RDS database name"
}

output "rds_username" {
  value       = aws_db_instance.mysql.username
  description = "RDS username"
  sensitive   = true
}

output "rds_password" {
  value       = var.db_password
  description = "RDS password"
  sensitive   = true
}