variable "snapshot_id" {
  description = "Snapshot ID to use for all volumes"
  type        = string
}

variable "volume_size" {
  description = "Volume size in GB for all volumes"
  type        = number
}

variable "worker_nodes" {
  description = "Worker nodes configuration with instance ID and availability zone"
  type = map(object({
    instance_id       = optional(string)
    availability_zone = string
  }))
}
