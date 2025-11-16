#!/bin/bash
set -e

# 1. Install AWS CLI
curl "https://awscli.amazonaws.com/awscli-exe-linux-aarch64.zip" -o "awscliv2.zip"
apt-get update
apt-get install -y unzip
unzip awscliv2.zip
./aws/install
rm -rf aws awscliv2.zip

# 2. Install Docker
apt-get update
apt-get install -y ca-certificates curl
install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
chmod a+r /etc/apt/keyrings/docker.asc

echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu \
  $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | \
  tee /etc/apt/sources.list.d/docker.list > /dev/null

apt-get update
apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

# Add ubuntu user to docker group
usermod -aG docker ubuntu

# 3. Mount data disk
mkdir -p /mnt/data
mount /dev/nvme1n1 /mnt/data || true
chown -R ubuntu:ubuntu /mnt/data

# Persist mount configuration
if ! grep -q '/dev/nvme1n1' /etc/fstab; then
  echo '/dev/nvme1n1 /mnt/data ext4 defaults,nofail 0 2' >> /etc/fstab
fi

# 4. Verify installation
echo "========== Installation Verification ==========" >> /var/log/setup.log
aws --version >> /var/log/setup.log 2>&1
docker --version >> /var/log/setup.log 2>&1
df -h /mnt/data >> /var/log/setup.log 2>&1
ls -lh /mnt/data/ >> /var/log/setup.log 2>&1

echo "Setup completed at $(date)" >> /var/log/setup.log
