include .env
export $(shell sed 's/=.*//' .env)

setup-aws-ec2-elb-s3:
	@mkdir -p ~/.aws
	@{ \
	  echo "[$(AWS_PROFILE_EC2_ELB_S3)]"; \
	  echo "aws_access_key_id = $(AWS_ACCESS_KEY_ID_EC2_ELB_S3)"; \
	  echo "aws_secret_access_key = $(AWS_SECRET_ACCESS_KEY_EC2_ELB_S3)"; \
	  echo ""; \
	} >> ~/.aws/credentials
	@{ \
	  echo "[profile $(AWS_PROFILE_EC2_ELB_S3)]"; \
	  echo "region = $(AWS_REGION_EC2_ELB_S3)"; \
	  echo "output = $(AWS_OUTPUT_EC2_ELB_S3)"; \
	  echo ""; \
	} >> ~/.aws/config
	@echo "AWS profile '$(AWS_PROFILE_EC2_ELB_S3)' has been configured."

setup-aws-kops:
	@mkdir -p ~/.aws
	@{ \
	  echo "[$(AWS_PROFILE_KOPS)]"; \
	  echo "aws_access_key_id = $(AWS_ACCESS_KEY_ID_KOPS)"; \
	  echo "aws_secret_access_key = $(AWS_SECRET_ACCESS_KEY_KOPS)"; \
	  echo ""; \
	} >> ~/.aws/credentials
	@{ \
	  echo "[profile $(AWS_PROFILE_KOPS)]"; \
	  echo "region = $(AWS_REGION_KOPS)"; \
	  echo "output = $(AWS_OUTPUT_KOPS)"; \
	  echo ""; \
	} >> ~/.aws/config
	@echo "AWS profile '$(AWS_PROFILE_KOPS)' has been configured."

setup-aws-zsh:
	@echo "" >> ~/.zshrc
	@echo "# Default AWS profile, check ~/.aws/credentials" >> ~/.zshrc
	@echo "export AWS_PROFILE=$(AWS_PROFILE_KOPS)" >> ~/.zshrc
	@echo "Added 'export AWS_PROFILE=$(AWS_PROFILE_KOPS)' to ~/.zshrc"

setup-aws: setup-aws-ec2-elb-s3 setup-aws-kops setup-aws-zsh
	@echo "All AWS profiles have been configured."

.PHONY: setup-aws-ec2-elb-s3 setup-aws-kops setup-aws-zsh setup-aws
