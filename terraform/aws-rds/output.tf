output "ssh_command" {
  description = "SSH command to connect to bastion"
  value       = "ssh -i ~/.ssh/${var.key_name}.pem ubuntu@${aws_instance.bastion.public_ip}"
}

output "mysql_connection_command" {
  description = "MySQL connection command from bastion"
  value       = "mysql -h ${aws_db_instance.twitter_denormalized.address} -u ${var.db_username} -p${var.db_password}"
}
