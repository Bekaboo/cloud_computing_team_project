# Application Load Balancer
resource "aws_lb" "main" {
  name               = "twitter-phase3-alb"
  internal           = false
  load_balancer_type = "application"
  security_groups    = [aws_security_group.alb.id]
  subnets            = data.aws_subnets.all.ids

  enable_deletion_protection       = false
  enable_cross_zone_load_balancing = true

  tags = {
    Name    = "twitter-phase3-alb"
    Project = var.project_tag
  }
}

# Target Group for Blockchain Service
resource "aws_lb_target_group" "blockchain" {
  name        = "twitter-phase3-blockchain-tg"
  port        = 8080
  protocol    = "HTTP"
  vpc_id      = data.aws_vpc.default.id
  target_type = "ip"

  health_check {
    enabled             = true
    healthy_threshold   = 3
    unhealthy_threshold = 3
    timeout             = 5
    interval            = 30
    path                = "/blockchain/health"
    protocol            = "HTTP"
    matcher             = "200"
  }

  deregistration_delay = 30

  tags = {
    Name    = "twitter-phase3-blockchain-tg"
    Project = var.project_tag
  }
}

# Target Group for QR Code Service
resource "aws_lb_target_group" "qrcode" {
  name        = "twitter-phase3-qrcode-tg"
  port        = 8080
  protocol    = "HTTP"
  vpc_id      = data.aws_vpc.default.id
  target_type = "ip"

  health_check {
    enabled             = true
    healthy_threshold   = 3
    unhealthy_threshold = 3
    timeout             = 5
    interval            = 30
    path                = "/qrcode/health"
    protocol            = "HTTP"
    matcher             = "200"
  }

  deregistration_delay = 30

  tags = {
    Name    = "twitter-phase3-qrcode-tg"
    Project = var.project_tag
  }
}

# Target Group for Twitter Service
resource "aws_lb_target_group" "twitter" {
  name        = "twitter-phase3-twitter-tg"
  port        = 8080
  protocol    = "HTTP"
  vpc_id      = data.aws_vpc.default.id
  target_type = "ip"

  health_check {
    enabled             = true
    healthy_threshold   = 3
    unhealthy_threshold = 3
    timeout             = 5
    interval            = 30
    path                = "/twitter/health"
    protocol            = "HTTP"
    matcher             = "200"
  }

  deregistration_delay = 30

  tags = {
    Name    = "twitter-phase3-twitter-tg"
    Project = var.project_tag
  }
}

# ALB Listener on port 80
resource "aws_lb_listener" "http" {
  load_balancer_arn = aws_lb.main.arn
  port              = "80"
  protocol          = "HTTP"

  # Default action - return 404
  default_action {
    type = "fixed-response"
    fixed_response {
      content_type = "text/plain"
      message_body = "Not Found"
      status_code  = "404"
    }
  }
}

# Listener Rule for Blockchain Service
resource "aws_lb_listener_rule" "blockchain" {
  listener_arn = aws_lb_listener.http.arn
  priority     = 100

  action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.blockchain.arn
  }

  condition {
    path_pattern {
      values = ["/blockchain*"]
    }
  }
}

# Listener Rule for QR Code Service
resource "aws_lb_listener_rule" "qrcode" {
  listener_arn = aws_lb_listener.http.arn
  priority     = 200

  action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.qrcode.arn
  }

  condition {
    path_pattern {
      values = ["/qrcode*"]
    }
  }
}

# Listener Rule for Twitter Service
resource "aws_lb_listener_rule" "twitter" {
  listener_arn = aws_lb_listener.http.arn
  priority     = 300

  action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.twitter.arn
  }

  condition {
    path_pattern {
      values = ["/twitter*"]
    }
  }
}
