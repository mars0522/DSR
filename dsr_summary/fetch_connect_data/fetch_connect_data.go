package fetchconnectdata

import (
	"database/sql"
	db "erp_bg_process/lib/database"
	"fmt"
)

func GetConnectData(main_conn *sql.DB) ([]interface{}, error) {
	// query := `select glid from (
	// 					SELECT DISTINCT
	// 					    FK_STS_COMPANY_ID,
	// 					    sts_fk_glusr_id AS glid,
	// 					    ASSIGNEDTO,
	// 					    (
	// 					        SELECT fk_iil_vertical_id
	// 					        FROM employee
	// 					        WHERE employeeid = ASSIGNEDTO
	// 					    ) AS sales_vertical,
	// 					    TELEASSIGNEDTO,
	// 					    (
	// 					        SELECT fk_iil_vertical_id
	// 					        FROM employee
	// 					        WHERE employeeid = TELEASSIGNEDTO
	// 					    ) AS tele_vertical
	// 					FROM
	// 					    sts_Dsr_call call,
	// 					    sts_company,
	// 					    glusr_usr,
	// 					    custtype
	// 					WHERE
	// 					    COMPANYID = call.FK_STS_COMPANY_ID
	// 					    AND sts_fk_glusr_id = GLUSR_USR_ID
	// 					    AND GLUSR_USR_CUSTTYPE_ID = CUSTTYPE_ID
	// 					    AND IS_CATALOG = -1
	// 					    AND TRUNC(STS_DSR_CALL_ENTRYDATE) >= TRUNC(SYSDATE) - 7
	// 					) where SALES_VERTICAL = 10 OR TELE_VERTICAL = 10`

	query := `select * from ( SELECT DISTINCT 
						    FK_STS_COMPANY_ID, 
						    sts_fk_glusr_id AS glid,
						    ASSIGNEDTO,
						    (
						        SELECT fk_iil_vertical_id 
						        FROM employee 
						        WHERE employeeid = ASSIGNEDTO
						    ) AS sales_vertical,
						    TELEASSIGNEDTO,
						    (
						        SELECT fk_iil_vertical_id 
						        FROM employee 
						        WHERE employeeid = TELEASSIGNEDTO
						    ) AS tele_vertical
						FROM 
						    sts_Dsr_call call,
						    sts_company,
						    glusr_usr,
						    custtype
						WHERE 
						    COMPANYID = call.FK_STS_COMPANY_ID
						    AND sts_fk_glusr_id = GLUSR_USR_ID
						    AND GLUSR_USR_CUSTTYPE_ID = CUSTTYPE_ID 
						    AND IS_CATALOG = -1 
						    AND TRUNC(STS_DSR_CALL_ENTRYDATE) >= TRUNC(SYSDATE) - 100 )
                            where glid = 236`
	res, err := db.SelectQuerySql(main_conn, query, nil)
	if err != nil {
		fmt.Println("Error in running the query in function GetConnectData:", err.Error())
		return nil, err
	}
	data := res["queryData"].([]interface{})
	return data, nil
}
