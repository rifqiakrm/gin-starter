package constant

// Permission keys

// Dashboard permissions
const (
	// PermDashboardView allows viewing the dashboard
	PermDashboardView = "dashboard:view"

	// PermDashboardAnalyticsView allows viewing dashboard analytics
	PermDashboardAnalyticsView = "dashboard:analytics:view"

	// PermDashboardAnalyticsExport allows exporting dashboard analytics
	PermDashboardAnalyticsExport = "dashboard:analytics:export"

	// PermDashboardManage allows managing the dashboard
	PermDashboardManage = "dashboard:manage"
)

// Course permissions
const (
	// PermCourseCreate allows creating a course
	PermCourseCreate = "course:create"

	// PermCourseView allows viewing a course
	PermCourseView = "course:view"

	// PermCourseList allows listing courses
	PermCourseList = "course:list"

	// PermCourseUpdate allows updating a course
	PermCourseUpdate = "course:update"

	// PermCourseDelete allows deleting a course
	PermCourseDelete = "course:delete"

	// PermCoursePublish allows publishing a course
	PermCoursePublish = "course:publish"

	// PermCourseEnroll allows enrolling in a course
	PermCourseEnroll = "course:enroll"

	// PermCourseUnenroll allows unenrolling from a course
	PermCourseUnenroll = "course:unenroll"

	// PermCourseContentCreate allows creating course content
	PermCourseContentCreate = "course:content:create"

	// PermCourseContentUpdate allows updating course content
	PermCourseContentUpdate = "course:content:update"

	// PermCourseContentDelete allows deleting course content
	PermCourseContentDelete = "course:content:delete"

	// PermCourseContentView allows viewing course content
	PermCourseContentView = "course:content:view"

	// PermCourseGrade allows grading a course
	PermCourseGrade = "course:grade"

	// PermCourseCertificateIssue allows issuing course certificates
	PermCourseCertificateIssue = "course:certificate:issue"

	// PermCourseProgressView allows viewing course progress
	PermCourseProgressView = "course:progress:view"

	// PermCourseProgressUpdate allows updating course progress
	PermCourseProgressUpdate = "course:progress:update"

	// PermCourseManage allows managing a course
	PermCourseManage = "course:manage"
)

// Orbit permissions
const (
	// PermOrbitCreate allows creating an orbit
	PermOrbitCreate = "orbit:create"

	// PermOrbitView allows viewing an orbit
	PermOrbitView = "orbit:view"

	// PermOrbitUpdate allows updating an orbit
	PermOrbitUpdate = "orbit:update"

	// PermOrbitDelete allows deleting an orbit
	PermOrbitDelete = "orbit:delete"

	// PermOrbitAssign allows assigning an orbit
	PermOrbitAssign = "orbit:assign"

	// PermOrbitComplete allows completing an orbit
	PermOrbitComplete = "orbit:complete"

	// PermOrbitManage allows managing an orbit
	PermOrbitManage = "orbit:manage"
)

// Circle (chat) permissions
const (
	// PermCircleView allows viewing a circle
	PermCircleView = "circle:view"

	// PermCircleChannelCreate allows creating circle channels
	PermCircleChannelCreate = "circle:channel:create"

	// PermCircleChannelUpdate allows updating circle channels
	PermCircleChannelUpdate = "circle:channel:update"

	// PermCircleChannelDelete allows deleting circle channels
	PermCircleChannelDelete = "circle:channel:delete"

	// PermCircleMessageCreate allows creating circle messages
	PermCircleMessageCreate = "circle:message:create"

	// PermCircleMessageDelete allows deleting circle messages
	PermCircleMessageDelete = "circle:message:delete"

	// PermCircleMessageModerate allows moderating circle messages
	PermCircleMessageModerate = "circle:message:moderate"

	// PermCircleMemberInvite allows inviting members to a circle
	PermCircleMemberInvite = "circle:member:invite"

	// PermCircleMemberRemove allows removing members from a circle
	PermCircleMemberRemove = "circle:member:remove"

	// PermCircleManage allows managing a circle
	PermCircleManage = "circle:manage"
)

// Schedule permissions
const (
	// PermScheduleView allows viewing schedules
	PermScheduleView = "schedule:view"

	// PermScheduleCreate allows creating schedules
	PermScheduleCreate = "schedule:create"

	// PermScheduleUpdate allows updating schedules
	PermScheduleUpdate = "schedule:update"

	// PermScheduleDelete allows deleting schedules
	PermScheduleDelete = "schedule:delete"

	// PermScheduleInvite allows inviting members to schedules
	PermScheduleInvite = "schedule:invite"

	// PermScheduleManage allows managing schedules
	PermScheduleManage = "schedule:manage"
)

// Resource permissions
const (
	// PermResourcesView allows viewing resources
	PermResourcesView = "resources:view"

	// PermResourcesFileUpload allows uploading files
	PermResourcesFileUpload = "resources:file:upload"

	// PermResourcesFileDownload allows downloading files
	PermResourcesFileDownload = "resources:file:download"

	// PermResourcesFileUpdate allows updating files
	PermResourcesFileUpdate = "resources:file:update"

	// PermResourcesFileDelete allows deleting files
	PermResourcesFileDelete = "resources:file:delete"

	// PermResourcesFolderCreate allows creating folders
	PermResourcesFolderCreate = "resources:folder:create"

	// PermResourcesFolderDelete allows deleting folders
	PermResourcesFolderDelete = "resources:folder:delete"

	// PermResourcesShare allows sharing resources
	PermResourcesShare = "resources:share"

	// PermResourcesManage allows managing resources
	PermResourcesManage = "resources:manage"
)

// User permissions
const (
	// PermUserView allows viewing users
	PermUserView = "user:view"

	// PermUserUpdate allows updating users
	PermUserUpdate = "user:update"

	// PermUserInvite allows inviting users
	PermUserInvite = "user:invite"

	// PermUserDeactivate allows deactivating users
	PermUserDeactivate = "user:deactivate"
)

// Role permissions
const (
	// PermRoleView allows viewing roles
	PermRoleView = "role:view"

	// PermRoleCreate allows creating roles
	PermRoleCreate = "role:create"

	// PermRoleUpdate allows updating roles
	PermRoleUpdate = "role:update"

	// PermRoleDelete allows deleting roles
	PermRoleDelete = "role:delete"

	// PermRoleAssign allows assigning roles
	PermRoleAssign = "role:assign"
)

// Permission management
const (
	// PermPermissionView allows viewing permissions
	PermPermissionView = "permission:view"

	// PermPermissionManage allows managing permissions
	PermPermissionManage = "permission:manage"
)

// People management
const (
	// PermPeopleManage allows managing people
	PermPeopleManage = "people:manage"
)

// Organization permissions
const (
	// PermOrganizationView allows viewing the organization
	PermOrganizationView = "organization:view"

	// PermOrganizationUpdate allows updating the organization
	PermOrganizationUpdate = "organization:update"

	// PermOrganizationDepartmentCreate allows creating departments
	PermOrganizationDepartmentCreate = "organization:department:create"

	// PermOrganizationDepartmentUpdate allows updating departments
	PermOrganizationDepartmentUpdate = "organization:department:update"

	// PermOrganizationDepartmentDelete allows deleting departments
	PermOrganizationDepartmentDelete = "organization:department:delete"

	// PermOrganizationMemberAdd allows adding members
	PermOrganizationMemberAdd = "organization:member:add"

	// PermOrganizationMemberRemove allows removing members
	PermOrganizationMemberRemove = "organization:member:remove"

	// PermOrganizationManage allows managing the organization
	PermOrganizationManage = "organization:manage"
)

// Reports permissions
const (
	// PermReportsView allows viewing reports
	PermReportsView = "reports:view"

	// PermReportsExport allows exporting reports
	PermReportsExport = "reports:export"

	// PermReportsAttendanceView allows viewing attendance reports
	PermReportsAttendanceView = "reports:attendance:view"

	// PermReportsCoursePerformance allows viewing course performance reports
	PermReportsCoursePerformance = "reports:course:performance"

	// PermReportsOrganizationPerformance allows viewing organization performance reports
	PermReportsOrganizationPerformance = "reports:organization:performance"

	// PermReportsManage allows managing reports
	PermReportsManage = "reports:manage"
)

// System permissions
const (
	// PermSystemSettingsView allows viewing system settings
	PermSystemSettingsView = "system:settings:view"

	// PermSystemSettingsUpdate allows updating system settings
	PermSystemSettingsUpdate = "system:settings:update"

	// PermSystemBackup allows performing system backups
	PermSystemBackup = "system:backup"

	// PermSystemAuditView allows viewing system audits
	PermSystemAuditView = "system:audit:view"

	// PermSystemLogsView allows viewing system logs
	PermSystemLogsView = "system:logs:view"

	// PermSystemManage allows managing the system
	PermSystemManage = "system:manage"
)
