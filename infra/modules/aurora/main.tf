variable "name_prefix" {
  type = string
}

variable "vpc_id" {
  type = string
}

variable "subnet_ids" {
  type        = list(string)
  description = "Subnets for the DB subnet group (prefer public for free-tier public RDS)"
}

variable "db_username" {
  type = string
}

variable "db_password" {
  type      = string
  sensitive = true
}

variable "allowed_security_group_ids" {
  type        = list(string)
  description = "Unused when publicly_accessible; kept for API compatibility"
  default     = []
}

variable "publicly_accessible" {
  type    = bool
  default = true
}

resource "aws_db_subnet_group" "this" {
  name       = "${var.name_prefix}-postgres"
  subnet_ids = var.subnet_ids
}

resource "aws_security_group" "db" {
  name_prefix = "${var.name_prefix}-postgres-"
  vpc_id      = var.vpc_id

  # Dev/free-tier: allow Postgres from the internet. Tighten for production.
  ingress {
    from_port   = 5432
    to_port     = 5432
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
    description = "Postgres (dev)"
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = {
    Name = "${var.name_prefix}-postgres-sg"
  }
}

# Free-tier eligible PostgreSQL (not Aurora — blocked on free-plan accounts).
resource "aws_db_instance" "this" {
  identifier                   = "${var.name_prefix}-postgres"
  engine                       = "postgres"
  engine_version               = "16"
  instance_class               = "db.t4g.micro"
  allocated_storage            = 20
  max_allocated_storage        = 100
  storage_type                 = "gp2"
  db_name                      = "gearhound"
  username                     = var.db_username
  password                     = var.db_password
  db_subnet_group_name         = aws_db_subnet_group.this.name
  vpc_security_group_ids       = [aws_security_group.db.id]
  publicly_accessible          = var.publicly_accessible
  skip_final_snapshot          = true
  deletion_protection          = false
  backup_retention_period      = 1
  performance_insights_enabled = false

  tags = {
    Name = "${var.name_prefix}-postgres"
  }
}

resource "aws_secretsmanager_secret" "db" {
  name = "${var.name_prefix}/database-url"
}

resource "aws_secretsmanager_secret_version" "db" {
  secret_id = aws_secretsmanager_secret.db.id
  secret_string = format(
    "postgres://%s:%s@%s:5432/%s?sslmode=require",
    var.db_username,
    urlencode(var.db_password),
    aws_db_instance.this.address,
    aws_db_instance.this.db_name
  )
}

output "cluster_endpoint" {
  value = aws_db_instance.this.address
}

output "database_url" {
  value     = aws_secretsmanager_secret_version.db.secret_string
  sensitive = true
}

output "security_group_id" {
  value = aws_security_group.db.id
}

output "database_secret_arn" {
  value = aws_secretsmanager_secret.db.arn
}
