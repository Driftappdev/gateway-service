# gateway-service

Single entrypoint for frontend traffic to auth/user domain services.

## security
- `/api/v1/users/*`, `/api/v1/roles/*`, `/api/v1/userroles/*`, `/api/v1/profiles/*`, `/api/v1/admin/profiles/*` require bearer token
- token is validated by calling `auth-service /api/v1/me`

## routing
- `/api/v1/auth/*` -> auth-service
- `/api/v1/me` -> auth-service
- `/api/v1/users/*` -> user-service
- `/api/v1/roles/*` -> role-service
- `/api/v1/userroles/*` -> userrole-service
- `/api/v1/profiles/*` -> user-profile-service (`/api/users/*`)
- `/api/v1/admin/profiles/*` -> user-profile-service (`/api/admin/users/*`)
