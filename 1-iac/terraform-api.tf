resource "aws_api_gateway_rest_api" "products_api" {
  name        = "products-api"
  description = "Products Analytics API"
}

resource "aws_api_gateway_resource" "analytics" {
  rest_api_id = aws_api_gateway_rest_api.products_api.id
  parent_id   = aws_api_gateway_rest_api.products_api.root_resource_id
  path_part   = "products"
}

resource "aws_api_gateway_resource" "analytics_endpoint" {
  rest_api_id = aws_api_gateway_rest_api.products_api.id
  parent_id   = aws_api_gateway_resource.analytics.id
  path_part   = "analytics"
}

resource "aws_api_gateway_method" "analytics_get" {
  rest_api_id   = aws_api_gateway_rest_api.products_api.id
  resource_id   = aws_api_gateway_resource.analytics_endpoint.id
  http_method   = "GET"
  authorization = "NONE"
}
