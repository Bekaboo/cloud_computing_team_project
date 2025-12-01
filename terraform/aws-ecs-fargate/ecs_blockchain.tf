resource "aws_ecs_task_definition" "blockchain" {
  family                   = "twitter-phase3-blockchain"
  network_mode             = "awsvpc"
  requires_compatibilities = ["FARGATE"]
  cpu                      = var.blockchain_cpu
  memory                   = var.blockchain_memory
  execution_role_arn       = aws_iam_role.ecs_task_execution_role.arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "ARM64"
  }

  container_definitions = jsonencode([
    {
      name      = "blockchain"
      image     = var.blockchain_image
      essential = true

      portMappings = [
        {
          containerPort = 8080
          protocol      = "tcp"
        }
      ]

      environment = [
        {
          name  = "TEAM_NAME"
          value = var.team_name
        },
        {
          name  = "TEAM_ACCOUNT_ID"
          value = var.team_aws_id
        },
        {
          name  = "RSA_N"
          value = var.rsa_n
        },
        {
          name  = "RSA_E"
          value = var.rsa_e
        },
        {
          name  = "RSA_D"
          value = var.rsa_d
        }
      ]
    }
  ])

  tags = {
    Name    = "twitter-phase3-blockchain-task"
    Project = var.project_tag
  }
}

# Blockchain ECS Service
resource "aws_ecs_service" "blockchain" {
  name             = "blockchain-service"
  cluster          = aws_ecs_cluster.main.id
  task_definition  = aws_ecs_task_definition.blockchain.arn
  desired_count    = var.blockchain_desired_count
  launch_type      = "FARGATE"
  platform_version = "1.4.0"

  network_configuration {
    subnets          = data.aws_subnets.default.ids
    security_groups  = [aws_security_group.ecs_tasks.id]
    assign_public_ip = true
  }

  load_balancer {
    target_group_arn = aws_lb_target_group.blockchain.arn
    container_name   = "blockchain"
    container_port   = 8080
  }

  deployment_maximum_percent         = 120
  deployment_minimum_healthy_percent = 0

  depends_on = [
    aws_lb_listener.http
  ]

  tags = {
    Name    = "twitter-phase3-blockchain-service"
    Project = var.project_tag
  }
}
