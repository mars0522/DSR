package generatesummary

import (
	"database/sql"
	db "erp_bg_process/lib/database"
	"erp_bg_process/lib/utils"
	"fmt"
	"os"
	"strings"

	// "regexp"
	"strconv"
	"sync"
	"time"
)

var workerName = "DSR_Summary_Cron"
var workerType = "Cron"
var mu sync.Mutex // global mutex
type ActivityData struct {
	Products_Added                 string `json:"products_added,omitempty"`
	Products_Removed               string `json:"products_removed,omitempty"`
	Mcat_Added                     string `json:"mcats_added,omitempty"`
	Mcat_Removed                   string `json:"mcats_removed,omitempty"`
	Buylead_Consumed               string `json:"buyleads_consumed,omitempty"`
	Call_backs                     string `json:"call_backs,omitempty"`
	Ticket_Closed                  string `json:"ticket_closed,omitempty"`
	Buyleads_marked_Not_Interested string `json:"buyleads_marked_not_interested,omitempty"`
}

type ConnectData struct {
	Connect_Mode          string       `json:"connect_mode,omitempty"`
	Call_type             string       `json:"call_type,omitempty"`
	Connect_result        string       `json:"connect_result,omitempty"`
	Connect_purpose       string       `json:"connect_purpose,omitempty"`
	Connect_status        string       `json:"connect_status,omitempty"`
	Connect_duration      float64      `json:"connect_duration,omitempty"`
	Connect_date_and_time string       `json:"connect_date_and_time,omitempty"`
	Comment               string       `json:"comment,omitempty"`
	Activity              ActivityData `json:"activity,omitempty"`
}

func GenerateSummary(redshift_conn *sql.DB, main_con *sql.DB, glid int64, wg *sync.WaitGroup, sem chan struct{}, apiKey string, apiURL string) (string, error) {
	var log utils.NewWorkerLogs
	start := time.Now()
	var logmap = make(map[string]interface{})
	log.LogData.GLID = strconv.FormatInt(glid, 10)
	log.WorkerName = workerName
	log.WorkerType = workerType
	defer Destructor(&log, logmap, wg)
	start1 := time.Now()
	histroy, err := GetHistoryData(redshift_conn, glid)
	timeTrack(start1, glid, "GetHistoryData")
	if err != nil {
		fmt.Printf("Error returned by function GetHistoryData: " + err.Error())
		utils.FailOnError(err, "Error returned by function GetHistoryData: "+err.Error(), workerName, workerType)
		return "", err
	}
	start2 := time.Now()
	summary, err := GenSum(histroy, glid, apiKey, apiURL)
	if err != nil {
		fmt.Println("Error returned by function GenSum : ", err.Error())
		utils.FailOnError(err, "Error returned by  GenSum function: "+err.Error(), workerName, workerType)
		return "", err
	}

	clean_json := strings.TrimPrefix(summary, "```json")
	clean_json = strings.TrimSuffix(clean_json, "```")
	clean_json = strings.TrimSpace(clean_json)
	// fileText := fmt.Sprintf("Glid: %d \n\n %s", glid, clean_json)
	// _, err = WriteInFile("Summary_gemini_2.5_pro.txt", fileText)
	// if err != nil {
	// 	fmt.Println("Error writing summary to file:", err)
	// }

	timeTrack(start2, glid, "GenSum")
	is_saved, err := SaveDSRSummary(main_con, clean_json, glid)
	logmap["summary_save"] = is_saved
	if err != nil {
		fmt.Println("Error returned by function SaveDSRSummary: ", err.Error())
		utils.FailOnError(err, "Error returned by  SaveDSRSummary function: "+err.Error(), workerName, workerType)
		return "", err
	}

	if is_saved {
		fmt.Println("is_saved:", is_saved)
		fmt.Println("Summary generated and saved on the table")
	}
	// freeing up the space
	<-sem
	timeTrack(start, glid, "GenerateSummary")
	return summary, err
}

func CheckConnection(main_con *sql.DB) *sql.DB {
	err := main_con.Ping()
	if err != nil {
		main_con, err = db.GetDatabaseConnection("main")
		if err != nil {
			fmt.Println("Error occred in opening the connection: " + err.Error())
			panic(err)
		}
	}
	return main_con
}

func Destructor(log *utils.NewWorkerLogs, logmap map[string]interface{}, wg *sync.WaitGroup) {
	utils.PanicHandler(workerName, workerType)
	log.LogData.DATA = utils.ConvertToJson(logmap)
	utils.NewWriteWorkerLog(log, "access")
	wg.Done()
}

func timeTrack(start time.Time, glid int64, name string) {
	elapsed := time.Since(start)
	fmt.Printf("function : %s For glid %d took %.2f seconds\n", name, glid, elapsed.Seconds())
}

func WriteInFile(fileName string, text string) (bool, error) {
	mu.Lock()         // acquire lock
	defer mu.Unlock() // release lock after write
	// =============================================================
	// File path
	filePath := fileName

	// Open file in append mode, create if not exists
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return false, err
	}
	defer file.Close()
	// Write text to file
	if _, err := file.WriteString(text); err != nil {
		fmt.Println("Error writing to file:", err)
		return false, err
	}
	return true, nil
	// ================================================================
}
