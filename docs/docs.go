package docs

import "github.com/swaggo/swag"

const docTemplate = `{
  "schemes": {{ marshal .Schemes }},
  "swagger": "2.0",
  "info": {
    "description": "{{escape .Description}}",
    "title": "{{.Title}}",
    "contact": {},
    "version": "{{.Version}}"
  },
  "host": "{{.Host}}",
  "basePath": "{{.BasePath}}",
  "paths": {
    "/subscriptions": {
      "get": {
        "produces": ["application/json"],
        "tags": ["subscriptions"],
        "summary": "List subscriptions",
        "parameters": [
          {"type": "string", "description": "User UUID", "name": "user_id", "in": "query"},
          {"type": "string", "description": "Service name", "name": "service_name", "in": "query"},
          {"type": "integer", "description": "Limit", "name": "limit", "in": "query"},
          {"type": "integer", "description": "Offset", "name": "offset", "in": "query"}
        ],
        "responses": {
          "200": {"description": "OK", "schema": {"type": "array", "items": {"$ref": "#/definitions/subscriptionResponse"}}},
          "400": {"description": "Bad Request", "schema": {"$ref": "#/definitions/errorResponse"}}
        }
      },
      "post": {
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "tags": ["subscriptions"],
        "summary": "Create subscription",
        "parameters": [{"description": "Subscription", "name": "request", "in": "body", "required": true, "schema": {"$ref": "#/definitions/subscriptionRequest"}}],
        "responses": {
          "201": {"description": "Created", "schema": {"$ref": "#/definitions/subscriptionResponse"}},
          "400": {"description": "Bad Request", "schema": {"$ref": "#/definitions/errorResponse"}},
          "500": {"description": "Internal Server Error", "schema": {"$ref": "#/definitions/errorResponse"}}
        }
      }
    },
    "/subscriptions/{id}": {
      "get": {
        "produces": ["application/json"],
        "tags": ["subscriptions"],
        "summary": "Get subscription",
        "parameters": [{"type": "string", "description": "Subscription ID", "name": "id", "in": "path", "required": true}],
        "responses": {
          "200": {"description": "OK", "schema": {"$ref": "#/definitions/subscriptionResponse"}},
          "404": {"description": "Not Found", "schema": {"$ref": "#/definitions/errorResponse"}}
        }
      },
      "put": {
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "tags": ["subscriptions"],
        "summary": "Update subscription",
        "parameters": [
          {"type": "string", "description": "Subscription ID", "name": "id", "in": "path", "required": true},
          {"description": "Subscription", "name": "request", "in": "body", "required": true, "schema": {"$ref": "#/definitions/subscriptionRequest"}}
        ],
        "responses": {
          "200": {"description": "OK", "schema": {"$ref": "#/definitions/subscriptionResponse"}},
          "400": {"description": "Bad Request", "schema": {"$ref": "#/definitions/errorResponse"}},
          "404": {"description": "Not Found", "schema": {"$ref": "#/definitions/errorResponse"}}
        }
      },
      "delete": {
        "tags": ["subscriptions"],
        "summary": "Delete subscription",
        "parameters": [{"type": "string", "description": "Subscription ID", "name": "id", "in": "path", "required": true}],
        "responses": {
          "204": {"description": "No Content"},
          "404": {"description": "Not Found", "schema": {"$ref": "#/definitions/errorResponse"}}
        }
      }
    },
    "/subscriptions/total": {
      "get": {
        "produces": ["application/json"],
        "tags": ["subscriptions"],
        "summary": "Calculate total subscription cost",
        "parameters": [
          {"type": "string", "description": "Period start MM-YYYY", "name": "from", "in": "query", "required": true},
          {"type": "string", "description": "Period end MM-YYYY", "name": "to", "in": "query", "required": true},
          {"type": "string", "description": "User UUID", "name": "user_id", "in": "query"},
          {"type": "string", "description": "Service name", "name": "service_name", "in": "query"}
        ],
        "responses": {
          "200": {"description": "OK", "schema": {"$ref": "#/definitions/totalResponse"}},
          "400": {"description": "Bad Request", "schema": {"$ref": "#/definitions/errorResponse"}}
        }
      }
    }
  },
  "definitions": {
    "subscriptionRequest": {
      "type": "object",
      "required": ["service_name", "price", "user_id", "start_date"],
      "properties": {
        "service_name": {"type": "string"},
        "price": {"type": "integer"},
        "user_id": {"type": "string"},
        "start_date": {"type": "string", "example": "07-2025"},
        "end_date": {"type": "string", "example": "12-2025"}
      }
    },
    "subscriptionResponse": {
      "type": "object",
      "properties": {
        "id": {"type": "string"},
        "service_name": {"type": "string"},
        "price": {"type": "integer"},
        "user_id": {"type": "string"},
        "start_date": {"type": "string"},
        "end_date": {"type": "string"},
        "created_at": {"type": "string"},
        "updated_at": {"type": "string"}
      }
    },
    "totalResponse": {
      "type": "object",
      "properties": {"total": {"type": "integer"}}
    },
    "errorResponse": {
      "type": "object",
      "properties": {"error": {"type": "string"}}
    }
  }
}`

var SwaggerInfo = &swag.Spec{
	Version:          "1.0",
	Host:             "",
	BasePath:         "/api/v1",
	Schemes:          []string{},
	Title:            "Online Subscriptions API",
	Description:      "REST API for aggregating user online subscriptions.",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
