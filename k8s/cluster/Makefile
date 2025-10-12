NAME ?= blockchain.k8s.local
PROFILE ?= NoodleHead-kops
KOPS_STATE_STORE := s3://kops-state-store-pfgxngue
INGRESS_NAME ?= app-ingress

export AWS_PROFILE=$(PROFILE)
export KOPS_STATE_STORE
export KOPS_CLUSTER_NAME=$(NAME)

.PHONY: up create plan apply validate kubeconfig status deploy ingress-host down

up: create apply kubeconfig validate status

create:
	kops create -f cluster.yaml
	kops create -f ig-master.yaml
	kops create -f ig-nodes.yaml

plan:
	kops update cluster --name $(NAME)

apply:
	kops update cluster --name $(NAME) --yes --admin=2400h

validate:
	kops validate cluster --wait 15m

kubeconfig:
	kops export kubecfg --admin --name $(NAME)

status:
	kubectl get nodes -o wide || true
	kubectl get pods -A | head -n 50 || true

deploy:
	kubectl apply -f ingress-alb.yaml

ingress-host:
	kubectl get ingress $(INGRESS_NAME) -o jsonpath='{.status.loadBalancer.ingress[0].hostname}'; echo

down:
	kops delete cluster --name $(NAME) --yes
