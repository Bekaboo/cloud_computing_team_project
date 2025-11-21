resource "aws_ecs_task_definition" "qrcode" {
  family                   = "twitter-phase3-qrcode"
  network_mode             = "awsvpc"
  requires_compatibilities = ["FARGATE"]
  cpu                      = var.qrcode_cpu
  memory                   = var.qrcode_memory
  execution_role_arn       = aws_iam_role.ecs_task_execution_role.arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "ARM64"
  }

  container_definitions = jsonencode([
    {
      name      = "qrcode"
      image     = var.qrcode_image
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
          name  = "AUTH_SERVICE_URL"
          value = "localhost:9000"
        }
      ]

      dependsOn = [
        {
          containerName = "auth"
          condition     = "START"
        }
      ]
    },
    {
      name      = "auth"
      image     = var.auth_image
      essential = true
      cpu       = 128

      portMappings = [
        {
          containerPort = 9000
          protocol      = "tcp"
        }
      ]
    }
  ])

  tags = {
    Name    = "twitter-phase3-qrcode-task"
    Project = var.project_tag
  }
}

# QR Code ECS Service
resource "aws_ecs_service" "qrcode" {
  name             = "qrcode-service"
  cluster          = aws_ecs_cluster.main.id
  task_definition  = aws_ecs_task_definition.qrcode.arn
  desired_count    = var.qrcode_desired_count
  launch_type      = "FARGATE"
  platform_version = "1.4.0"

  network_configuration {
    subnets          = data.aws_subnets.default.ids
    security_groups  = [aws_security_group.ecs_tasks.id]
    assign_public_ip = true
  }

  load_balancer {
    target_group_arn = aws_lb_target_group.qrcode.arn
    container_name   = "qrcode"
    container_port   = 8080
  }

  deployment_maximum_percent         = 120
  deployment_minimum_healthy_percent = 0

  depends_on = [
    aws_lb_listener.http
  ]

  tags = {
    Name    = "twitter-phase3-qrcode-service"
    Project = var.project_tag
  }
}
