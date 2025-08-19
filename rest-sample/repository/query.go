package repository

const (
	UserHome = `SELECT H.HOME_ID, H.HOME_NAME
		FROM		HOME_TABLE H
		WHERE 		H.HOME_ID = ?
		AND			H.USER_NO = ?
		`
)
