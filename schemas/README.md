# Stage output schemas

JSON Schemas for the files the vision pipeline writes at each stage. They are the
contract between the Python vision worker and the Go backend: Go never imports
model code and Python never touches the application tables.

Empty until phase V1. Every schema added here carries a `pipeline_version` field.
