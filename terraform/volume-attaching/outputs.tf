output "attachment_info" {
  description = "Volume attachment information"
  value = {
    for k, v in aws_volume_attachment.worker_attachments : k => {
      volume_id   = v.volume_id
      instance_id = v.instance_id
      device_name = v.device_name
    }
  }
}
