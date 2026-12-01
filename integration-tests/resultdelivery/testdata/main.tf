resource "terraform_data" "proof" {
  input = "result-delivery-proof"
}

output "platform_orchestrator_metadata" {
  value = {
    proof = {
      id = terraform_data.proof.id
    }
  }
}
