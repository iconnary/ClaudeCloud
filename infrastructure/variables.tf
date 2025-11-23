variable "project_id" {
  description = "GCP Project ID"
  type        = string
}

variable "region" {
  description = "GCP Region"
  type        = string
  default     = "us-central1"
}

variable "zone" {
  description = "GCP Zone"
  type        = string
  default     = "us-central1-a"
}

variable "database_name" {
  description = "CloudSQL database name"
  type        = string
  default     = "scifipoll"
}

variable "database_user" {
  description = "CloudSQL database user"
  type        = string
  default     = "scifipoll"
}

variable "database_password" {
  description = "CloudSQL database password"
  type        = string
  sensitive   = true
}

variable "backend_image" {
  description = "Backend container image URL"
  type        = string
}

variable "frontend_image" {
  description = "Frontend container image URL"
  type        = string
}

variable "app_name" {
  description = "Application name"
  type        = string
  default     = "scifipoll"
}

variable "environment" {
  description = "Environment (dev, staging, prod)"
  type        = string
  default     = "dev"
}
