output "volume_info" {
  description = "Created volume information"
  value = {
    for k, v in aws_ebs_volume.worker_volumes : k => {
      volume_id         = v.id
      availability_zone = v.availability_zone
    }
  }
}
