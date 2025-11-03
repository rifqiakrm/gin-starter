// Package cache provides caching utilities.
package cache

const (
	// FiveMinutes is ttl for the cache
	FiveMinutes = 300
	// OneHour is ttl for the cache
	OneHour = 3600
	// OneMonth is ttl for the cache
	OneMonth = 2592000
)

const (
	prefix = "gin-starter"
	// AuthToken is a redis key for find auth token of the user
	AuthToken = prefix + ":auth:token:%v"
	// UserOrgIDByUserID is a redis key for storing org id for user id
	UserOrgIDByUserID = prefix + ":user:org:%v"
	// UserFindByID is a redis key for find user by its id.
	UserFindByID = prefix + ":auth:find-by-user-id:%v"
	// UserFindByEmail is a redis key for find user by its email.
	UserFindByEmail = prefix + ":auth:find-by-email:%v"
	// UserRoleFindByUserID is a redis key for find role by user id.
	UserRoleFindByUserID = prefix + ":user-role:find-by-auth-id:%v"
	// UserPermissionsByUserID is a redis key for storing all user permission by user ID
	UserPermissionsByUserID = prefix + ":user:permission:%v"

	// PermissionFindByName is a redis key for find cms permission by name.
	PermissionFindByName = prefix + ":permission:find-by-name:%v"
	// RolesPermissionFindByRoleID is a redis key for find role permission by role id.
	RolesPermissionFindByRoleID = prefix + ":roles:find-by-role-id:%v"
	// RoleFindByID is a redis key for find cms role by id.
	RoleFindByID = prefix + ":role:find-by-id:%v"

	// MstSectionIconFindByID is a redis key for mst section icon by id.
	MstSectionIconFindByID = prefix + ":section-icon:find-by-id:%v"
	// MstSectionIconFindByName is a redis key for mst section icon by name.
	MstSectionIconFindByName = prefix + ":section-icon:find-by-name:%v"
	// CourseFindByID is a redis key course by id.
	CourseFindByID = prefix + ":course:find-by-id:%v"
	// ActivityTypeFindByID is a redis key activity type by id.
	ActivityTypeFindByID = prefix + ":activity-type:find-by-id:%v"
	// CategoryFindByID is a redis key category by id.
	CategoryFindByID = prefix + ":category:find-by-id:%v"
	// MaterialTypeFindByID is a redis key material type by id.
	MaterialTypeFindByID = prefix + ":material-type:find-by-id:%v"
	// CrsSectionFindByID is a redis key course section by id.
	CrsSectionFindByID = prefix + ":course-section:find-by-id:%v"
	// CrsSectionFindByCourseID is a redis key course section by course id.
	CrsSectionFindByCourseID = prefix + ":course-section:find-by-course-id:%v"
	// CrsActivityFindByID is a redis key course activity by id.
	CrsActivityFindByID = prefix + ":course-activity:find-by-id:%v"
	// CrsMaterialFindByID is a redis key course material by id.
	CrsMaterialFindByID = prefix + ":course-material:find-by-id:%v"

	// CircleFindByID is a redis key to find circle by id
	CircleFindByID = prefix + ":circle:find-by-id:%v"
	// ChannelCategoryFindByID is a redis key to find channel category by id
	ChannelCategoryFindByID = prefix + ":circle:channel-category:find-by-id:%v"
	// ChannelCategoryFindByCircleID is a redis key to find channel category by id
	ChannelCategoryFindByCircleID = prefix + ":circle:channel-category:find-by-circle-id:%v"
	// ChannelFindByID is a redis key to find channel category by id
	ChannelFindByID = prefix + ":circle:channel:find-by-id:%v"
	// ChannelFindByName is a redis key to find channel by name
	ChannelFindByName = prefix + ":channel:find-by-name:%v"
	// ThreadFindByID is a redis key to find threads
	ThreadFindByID = prefix + ":threads:find-by-id:%v"

	// ItemFindByName is a redis key to find item by name
	ItemFindByName = prefix + ":item:find-by-name:%v"
	// ItemFindByID is a redis key to find item by name
	ItemFindByID = prefix + ":item:find-by-id:%v"
)
