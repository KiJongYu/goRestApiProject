package repository

import (
	"rest-sample/entity"
	"rest-sample/exception"
)

func (m *MysqlRepository) UserHome(userNo string, homeId string) (*entity.UserHome, error) {
	row := m.reader.QueryRow(UserHome, userNo, homeId)
	var userHome entity.UserHome
	err := row.Scan(&userHome.HomeId, &userHome.HomeName)
	if err != nil {
		return nil, exception.ERR_NODATA
	}
	return &userHome, nil
}
