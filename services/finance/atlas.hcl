data "external_schema" "gorm" {
  program = [
    "sh", "-c",
    "go run ariga.io/atlas-provider-gorm load --path ./internal/model/db --dialect postgres",
  ]
}

env "local" {
  src = data.external_schema.gorm.url
  dev = "postgres://localhost:5432/nimbus_atlas_dev?sslmode=disable&search_path=public"
  url = "postgres://nimbus:nimbus@localhost:5432/nimbus?sslmode=disable"
  migration {
    dir = "file://migrations/postgres"
  }
}

env "prod" {
  url = getenv("FINANCE_POSTGRES_DB_URL")
  migration {
    dir = "file://migrations/postgres"
  }
}
