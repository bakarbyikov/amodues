#!/usr/bin/env bash

export configPath=`readlink -f config.yaml`
export swaggerPath=`readlink -f internal/pb/swagger/students_api/students.swagger.json`
go run cmd/app/main.go