# Website/System Maintenance Workflow

This use case demonstrates a runtime workflow for automated maintenance of a website or mini-system. The workflow includes health checks, backups, log cleanup, update management, and notifications.

## Overview

The maintenance workflow automates common maintenance tasks:
1. **Health Check** - Verify system health before maintenance
2. **Backup** - Create system backup before any changes
3. **Log Cleanup** - Remove old logs and free disk space
4. **Update Check** - Check for available updates
5. **Update Application** - Apply updates if available
6. **Verification** - Verify updates were applied correctly
7. **Rollback** - Rollback updates if verification fails
8. **Notification** - Notify stakeholders of maintenance status

## Workflow Definition

The workflow is defined in `maintenance-workflow.json` and includes:
- **20 nodes** covering all maintenance steps
- **Error handling** at each critical step
- **Conditional branching** for update decisions
- **Comprehensive notifications** for success and failure cases

## Usage

### 1. Start the Workflow Demo

```bash
go run ./examples/workflow-demo
```

### 2. Register the Maintenance Workflow

```bash
curl -X POST http://localhost:8081/workflows \
  -H "Content-Type: application/json" \
  -d @maintenance-workflow.json
```

### 3. Execute Maintenance Workflow

```bash
curl -X POST http://localhost:8080/api/maintenance \
  -H "Content-Type: application/json" \
  -d '{
    "target": "website",
    "backupEnabled": true
  }'
```

### 4. Check Execution Status

```bash
curl http://localhost:8081/executions/{executionId}
```

## Workflow Nodes

### Start Node
- **Type**: `manual`
- **Purpose**: Entry point for the workflow
- **Next**: `health-check`

### Health Check Node
- **Type**: `function`
- **Function**: `checkHealth`
- **Purpose**: Verify system health (HTTP, database, disk, memory)
- **On Success**: `check-status`
- **On Error**: `health-failed`

### Check Status Node
- **Type**: `condition`
- **Purpose**: Validate health check results
- **True**: `backup`
- **False**: `health-failed`

### Backup Node
- **Type**: `function`
- **Function**: `createBackup`
- **Purpose**: Create system backup (database, files, config)
- **On Success**: `verify-backup`
- **On Error**: `backup-failed`

### Verify Backup Node
- **Type**: `condition`
- **Purpose**: Verify backup was successful
- **True**: `cleanup-logs`
- **False**: `backup-failed`

### Cleanup Logs Node
- **Type**: `function`
- **Function**: `cleanupLogs`
- **Purpose**: Remove old logs and free disk space
- **On Success**: `check-updates`
- **On Error**: `cleanup-failed` (non-critical, continues)

### Check Updates Node
- **Type**: `function`
- **Function**: `checkUpdates`
- **Purpose**: Check for available updates (packages, security patches)
- **On Success**: `update-decision`
- **On Error**: `update-check-failed` (non-critical, continues)

### Update Decision Node
- **Type**: `condition`
- **Purpose**: Determine if updates should be applied
- **True**: `apply-updates`
- **False**: `maintenance-complete`

### Apply Updates Node
- **Type**: `function`
- **Function**: `applyUpdates`
- **Purpose**: Download and apply available updates
- **On Success**: `verify-updates`
- **On Error**: `update-failed`

### Verify Updates Node
- **Type**: `function`
- **Function**: `verifyUpdates`
- **Purpose**: Verify updates were applied correctly
- **On Success**: `update-verification`
- **On Error**: `update-failed`

### Update Verification Node
- **Type**: `condition`
- **Purpose**: Check if updates are verified
- **True**: `maintenance-complete`
- **False**: `rollback-updates`

### Rollback Updates Node
- **Type**: `function`
- **Function**: `rollbackUpdates`
- **Purpose**: Rollback updates if verification fails
- **On Success**: `maintenance-complete`
- **On Error**: `rollback-failed`

### Complete Maintenance Node
- **Type**: `function`
- **Function**: `completeMaintenance`
- **Purpose**: Generate maintenance summary
- **Next**: `notify-success`

### Notify Success Node
- **Type**: `function`
- **Function**: `notifyMaintenance`
- **Purpose**: Send success notification

### Error Handler Nodes
- `health-failed` - Health check failure
- `backup-failed` - Backup failure
- `cleanup-failed` - Cleanup failure (non-critical)
- `update-check-failed` - Update check failure (non-critical)
- `update-failed` - Update application failure
- `rollback-failed` - Rollback failure (critical)
- `notify-failure` - Send failure notification

## Custom Functions

### checkHealth
Performs system health checks:
- HTTP endpoint availability
- Database connectivity
- Disk space
- Memory usage
- Service status

**Returns**: Health status with detailed check results

### createBackup
Creates system backup:
- Database backup
- File backup
- Configuration backup
- Backup metadata

**Returns**: Backup ID, path, size, and timestamp

### cleanupLogs
Cleans up old logs:
- Remove old log files
- Compress archived logs
- Clean temporary files

**Returns**: Files removed count and space freed

### checkUpdates
Checks for available updates:
- Package updates
- Security patches
- Application updates

**Returns**: Update availability and list of updates

### applyUpdates
Applies available updates:
- Download updates
- Apply patches
- Restart services if needed

**Returns**: Updates applied count and status

### verifyUpdates
Verifies applied updates:
- Update integrity check
- System functionality test
- Service health check

**Returns**: Verification status

### rollbackUpdates
Rolls back updates:
- Restore from backup
- Revert changes
- Restart services

**Returns**: Rollback status

### completeMaintenance
Completes maintenance and generates summary:
- Maintenance duration
- Summary of all operations
- Final status

**Returns**: Complete maintenance report

### notifyMaintenance
Sends notifications:
- Email notification
- Slack message
- Log entry
- Monitoring system update

**Returns**: Notification status

## Example Request

```json
{
  "target": "website",
  "backupEnabled": true,
  "cleanupEnabled": true,
  "updateEnabled": true
}
```

## Example Response (Success)

```json
{
  "executionId": "exec-123456",
  "status": "completed",
  "outputs": {
    "notify-success": {
      "notifiedAt": "2024-01-15T10:30:00Z",
      "status": "completed",
      "message": "Maintenance completed successfully",
      "channels": ["email", "slack", "log"],
      "recipients": ["admin@example.com", "ops-team@example.com"]
    }
  }
}
```

## Example Response (Failure)

```json
{
  "executionId": "exec-123456",
  "status": "failed",
  "outputs": {
    "notify-failure": {
      "notifiedAt": "2024-01-15T10:30:00Z",
      "status": "failed",
      "error": "backup_failed",
      "message": "Backup operation failed. Maintenance aborted.",
      "channels": ["email", "slack", "log"]
    }
  }
}
```

## Error Handling

The workflow includes comprehensive error handling:

1. **Critical Errors** (abort maintenance):
   - Health check failure
   - Backup failure

2. **Non-Critical Errors** (continue maintenance):
   - Log cleanup failure
   - Update check failure

3. **Update Errors** (rollback):
   - Update application failure
   - Update verification failure

4. **Critical Update Errors** (manual intervention):
   - Rollback failure

## Integration Points

### Real-World Implementation

To use this workflow in production, replace the simulated functions with real implementations:

1. **Health Check**: Integrate with monitoring systems (Prometheus, Nagios, etc.)
2. **Backup**: Use actual backup tools (pg_dump, rsync, tar, etc.)
3. **Log Cleanup**: Implement log rotation and cleanup scripts
4. **Updates**: Integrate with package managers (apt, yum, npm, etc.)
5. **Notifications**: Integrate with email/Slack/Teams APIs

### Scheduled Execution

The workflow can be triggered via:
- **Schedule trigger**: Cron-based automatic execution
- **Event trigger**: EventBus event (e.g., maintenance window)
- **Webhook trigger**: External system trigger
- **Manual trigger**: API call (as shown in examples)

## Benefits

1. **Automation**: Reduces manual maintenance tasks
2. **Reliability**: Consistent maintenance procedures
3. **Safety**: Backup before changes, rollback on failure
4. **Visibility**: Comprehensive logging and notifications
5. **Flexibility**: Easy to modify workflow steps
6. **Scalability**: Can be applied to multiple systems

## Extensions

Possible extensions to this workflow:

1. **Database Maintenance**: Add database-specific tasks (vacuum, reindex)
2. **Security Scanning**: Add security vulnerability scanning
3. **Performance Testing**: Add performance benchmarks
4. **Multi-System**: Support for multiple systems in parallel
5. **Maintenance Windows**: Schedule during specific time windows
6. **Approval Workflow**: Require approval before applying updates

