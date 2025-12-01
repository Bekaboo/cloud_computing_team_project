output "alb_dns_name" {
  description = "DNS name of the Application Load Balancer"
  value       = aws_lb.main.dns_name
}

output "ecs_cluster_name" {
  description = "Name of the ECS cluster"
  value       = aws_ecs_cluster.main.name
}

output "scale_blockchain" {
  description = "Command to scale blockchain service"
  value       = "aws ecs update-service --cluster ${aws_ecs_cluster.main.name} --service ${aws_ecs_service.blockchain.name} --desired-count <COUNT>"
}

output "scale_qrcode" {
  description = "Command to scale QR code service"
  value       = "aws ecs update-service --cluster ${aws_ecs_cluster.main.name} --service ${aws_ecs_service.qrcode.name} --desired-count <COUNT>"
}

output "scale_twitter" {
  description = "Command to scale twitter service"
  value       = "aws ecs update-service --cluster ${aws_ecs_cluster.main.name} --service ${aws_ecs_service.twitter.name} --desired-count <COUNT>"
}
