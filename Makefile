.PHONY: build-backend package-backend test-backend deploy-frontend terraform-plan terraform-apply clean

# Backend
build-backend:
	cd backend && make build-all

package-backend:
	cd backend && make package

test-backend:
	cd backend && make test

# Frontend
deploy-frontend:
	cd frontend && npm run build

# Terraform
terraform-plan-stg:
	cd infra/envs/stg && terraform plan

terraform-apply-stg:
	cd infra/envs/stg && terraform apply

terraform-plan-prod:
	cd infra/envs/prod && terraform plan

terraform-apply-prod:
	cd infra/envs/prod && terraform apply

# Clean
clean:
	cd backend && make clean
