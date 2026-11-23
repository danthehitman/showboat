resource "aws_resourcegroups_group" "project" {
  name        = local.name
  description = "Shipshape development resources managed by Terraform"
  resource_query {
    type = "TAG_FILTERS_1_0"
    query = jsonencode({
      ResourceTypeFilters = ["AWS::AllSupported"]
      TagFilters = [
        { Key = "Project", Values = ["shipshape"] },
        { Key = "Environment", Values = ["dev"] }
      ]
    })
  }
}
