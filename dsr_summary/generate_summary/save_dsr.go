package generatesummary

import (
	"database/sql"
	"encoding/json"
	db "erp_bg_process/lib/database"
	"erp_bg_process/lib/utils"
	"fmt"
	"strconv"

	"github.com/godror/godror"
)

func SaveDSRSummary(main_conn *sql.DB, summary string, glid int64) (bool, error) {
	// check if glid already exist in the sts_dsr_summary table
	exist, err := IsSummaryExist(main_conn, glid)
	var query string
	if err != nil {
		fmt.Println("Error returned by function IsSummaryExist:", err.Error())
		return false, err
	}
	if exist > 0 {
		query = `update sts_dsr_summary set user_summary = :summary,LAST_MODIFIED = sysdate where fk_usr_glusr_id =: glid`
	} else {
		query = `Insert into sts_dsr_summary (user_summary,fk_usr_glusr_id,ENTERED_ON,LAST_MODIFIED) values(:summary,:glid,sysdate,sysdate)`
	}
	params := make([]interface{}, 2)
	params[0] = summary
	params[1] = glid
	rows, err := db.InsertQuerySql(main_conn, query, params)
	if err != nil {
		fmt.Println("Error while inserting the data: ", err.Error())
		return false, err
	}
	if rows > 0 {
		return true, nil
	}
	return false, err
}

func IsSummaryExist(main_con *sql.DB, glid int64) (int64, error) {
	query := `select count(*) as count from sts_dsr_summary where fk_usr_glusr_id =: glid`
	params := make([]interface{}, 0)
	params = append(params, glid)
	res, err := db.SelectQuerySql(main_con, query, params)
	if err != nil {
		fmt.Println("Error occured in function IsSummaryExist :", err.Error())
		return 0, err
	}
	queryData := res["queryData"].([]interface{})
	data := queryData[0].(map[string]interface{})
	count, _ := strconv.ParseInt(data["COUNT"].(godror.Number).String(), 10, 64)
	return count, nil
}

func GetHistoryData(redshift *sql.DB, glid int64) (string, error) {
	query := `SELECT 
    glid,
    connect_start_date,
    connect_purpose,
    connect_result,
    connect_type,
    json_extract_path_text(connect_dtls, 'Details', 'call_type') AS call_type,
    json_extract_path_text(connect_dtls, 'Details', 'call_status') AS call_status,
    json_extract_path_text(prd_dtls , 'Summ','prd_added') AS products_added,
    json_extract_path_text(prd_dtls ,'Summ', 'prd_del') AS products_removed,
    json_extract_path_text(prd_dtls ,'Summ', 'new_mcat_mapped') AS mcats_added,
    json_extract_path_text(prd_dtls ,'Summ', 'neg_mcat') AS mcats_removed,
    json_extract_path_text(ticket_dtls  ,'Summ','ticket_closed') AS ticket_closed,
    json_extract_path_text(engagement_dtls   ,'Summ', 'bl_consumed') AS buyleads_consumed,
    json_extract_path_text(engagement_dtls   ,'Summ', 'blni') AS buyleads_marked_not_interested,
		json_extract_path_text(conn_mis_summ    ,'callbacks') AS call_backs,
    connect_duration,
    comments
FROM 
    im_datamart_bi.dsr_connects
WHERE 
    glid = $1
    AND connect_start_date >= CURRENT_DATE - INTERVAL '3 months' order by connect_start_date desc`
	params := make([]interface{}, 1)
	params[0] = glid
	res, err := db.SelectQuerySql(redshift, query, params)
	if err != nil {
		fmt.Println("Error: ", err)
		utils.FailOnError(err, "Error running in query in GenerateSummary function: "+err.Error(), workerName, workerType)
		return "", err
	}
	var connect_data_arr []ConnectData
	queryData := res["queryData"].([]interface{})
	if len(queryData) > 0 {
		for _, item := range queryData {
			var connect_data ConnectData
			data := item.(map[string]interface{})

			val, ok := data["connect_purpose"]
			if ok && val != nil {
				connect_data.Connect_purpose = val.(string)
			}
			val, ok = data["call_type"]
			if ok && val != nil {
				connect_data.Call_type = val.(string)
			}
			val, ok = data["connect_result"]
			if ok && val != nil {
				connect_data.Connect_result = val.(string)
			}
			val, ok = data["call_status"]
			if ok && val != nil {
				connect_data.Connect_status = val.(string)
			}
			val, ok = data["connect_start_date"]
			if ok && val != nil {
				connect_data.Connect_date_and_time = val.(string)
			}
			val, ok = data["connect_type"]
			if ok && val != nil {
				connect_data.Connect_Mode = val.(string)
			}
			val, ok = data["products_added"]
			if ok && val != nil {
				connect_data.Activity.Products_Added = val.(string)
			}
			val, ok = data["products_removed"]
			if ok && val != nil {
				connect_data.Activity.Products_Removed = val.(string)
			}
			val, ok = data["mcats_added"]
			if ok && val != nil {
				connect_data.Activity.Mcat_Added = val.(string)
			}
			val, ok = data["mcats_removed"]
			if ok && val != nil {
				connect_data.Activity.Mcat_Removed = val.(string)
			}
			val, ok = data["ticket_closed"]
			if ok && val != nil {
				connect_data.Activity.Ticket_Closed = val.(string)
			}
			val, ok = data["buyleads_consumed"]
			if ok && val != nil {
				connect_data.Activity.Buylead_Consumed = val.(string)
			}
			val, ok = data["buyleads_marked_not_interested"]
			if ok && val != nil {
				connect_data.Activity.Buyleads_marked_Not_Interested = val.(string)
			}
			val, ok = data["comments"]
			if ok && val != nil {
				connect_data.Comment = val.(string)
			}
			val, ok = data["call_backs"]
			if ok && val != nil {
				connect_data.Activity.Call_backs = val.(string)
			}
			val, ok = data["connect_duration"]
			if ok && val != nil {
				connect_data.Connect_duration = val.(float64)
			}
			connect_data_arr = append(connect_data_arr, connect_data)
		}
	}
	prettyJSON, err := json.MarshalIndent(connect_data_arr, "", "  ")
	// fmt.Println("Generated history for glid:", string(prettyJSON))
	if err != nil {
		fmt.Println("Error marshalling JSON:", err)
		return "", err
	}
	// fmt.Println(string(prettyJSON))
	fmt.Println("history generated for a glid: ", glid)
	return string(prettyJSON), nil

}
