resource "aws_ecs_task_definition" "twitter" {
  family                   = "twitter-phase3-twitter"
  network_mode             = "awsvpc"
  requires_compatibilities = ["FARGATE"]
  cpu                      = var.twitter_cpu
  memory                   = var.twitter_memory
  execution_role_arn       = aws_iam_role.ecs_task_execution_role.arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "ARM64"
  }

  container_definitions = jsonencode([
    {
      name      = "twitter"
      image     = var.twitter_image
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
          name  = "MYSQL_HOST"
          value = var.mysql_host
        },
        {
          name  = "MYSQL_PORT"
          value = var.mysql_port
        },
        {
          name  = "MYSQL_NAME"
          value = var.mysql_database
        },
        {
          name  = "MYSQL_USER"
          value = var.mysql_user
        },
        {
          name  = "MYSQL_PASSWORD"
          value = var.mysql_password
        }
      ]
    }
  ])

  tags = {
    Name    = "twitter-phase3-twitter-task"
    Project = var.project_tag
  }
}

# Twitter ECS Service
resource "aws_ecs_service" "twitter" {
  name             = "twitter-service"
  cluster          = aws_ecs_cluster.main.id
  task_definition  = aws_ecs_task_definition.twitter.arn
  desired_count    = var.twitter_desired_count
  launch_type      = "FARGATE"
  platform_version = "1.4.0"

  network_configuration {
    subnets          = data.aws_subnets.default.ids
    security_groups  = [aws_security_group.ecs_tasks.id]
    assign_public_ip = true
  }

  load_balancer {
    target_group_arn = aws_lb_target_group.twitter.arn
    container_name   = "twitter"
    container_port   = 8080
  }

  deployment_maximum_percent         = 120
  deployment_minimum_healthy_percent = 0

  depends_on = [
    aws_lb_listener.http
  ]

  tags = {
    Name    = "twitter-phase3-twitter-service"
    Project = var.project_tag
  }
}
