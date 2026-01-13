# AWS Go Lambda API Project

This project implements a serverless API using AWS Lambda, API Gateway, and DynamoDB with Go and AWS CDK.

## 🔒 Security Setup (IMPORTANT)

Before running this project, you **must** set up environment variables:

1. Copy the example environment file:
   ```bash
   cp .env.example .env
   ```

2. Edit `.env` and replace the placeholder values:
   ```bash
   JWT_SECRET=your-actual-super-secret-jwt-key-here
   ```

3. **Never commit the `.env` file** - it's already in `.gitignore`

## Project Structure

- `/lambda` - Lambda function source code
- `/lambda/api` - API handlers
- `/lambda/middleware` - JWT authentication middleware
- `/lambda/types` - Data types and JWT utilities
- `aws-go.go` - CDK infrastructure definition

## Useful commands

 * `cdk deploy`      deploy this stack to your default AWS account/region
 * `cdk diff`        compare deployed stack with current state
 * `cdk synth`       emits the synthesized CloudFormation template
 * `go test`         run unit tests

## Environment Variables

The application uses the following environment variables:

- `JWT_SECRET` - Secret key for signing JWT tokens (required)
- `AWS_REGION` - AWS region for deployment (optional, defaults to CDK settings)
