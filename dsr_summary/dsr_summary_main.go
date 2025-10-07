package main

import (
	"database/sql"
	"erp_bg_process/config"

	// fetchdata "erp_bg_process/csd_app/dsr_summary/fetch_connect_data"
	summary "erp_bg_process/csd_app/dsr_summary/generate_summary"
	db "erp_bg_process/lib/database"
	"erp_bg_process/lib/utils"
	"fmt"
	"sync"
	"time"
)

var workerName = "DSR_Summary_Cron"
var workerType = "Cron"

func init() {
	config.InitiateEnv()
}

func main() {
	var logs utils.NewWorkerLogs
	var start, end float64
	defer func() {
		utils.PanicHandler(workerName, workerType)
		fmt.Println("DB Close")
		err := db.ClosePostgresConnection("redshift")
		if err != nil {
			fmt.Println("Could not close the redshift database because of following err " + err.Error() + " ...!!!")
		}
		err = db.CloseOracleConnection("main")
		if err != nil {
			fmt.Println("Could not close the main database because of following err " + err.Error() + " ...!!!")
		}
		end = utils.GetTimeInNanoSeconds()
		logs.RequestEnd = time.Now().Format("January 02, 2006 15:04:05")
		logs.ResponseTime = utils.FloatToString((end - start) / 1000000)
		utils.NewWriteWorkerLog(&logs, "access")
	}()
	logs.WorkerName = workerName
	logs.WorkerType = workerType
	redshift_conn, err := db.GetDatabaseConnection("redshift")
	if err != nil {
		fmt.Println(err.Error())
		panic(err)
	}
	err = redshift_conn.Ping()
	if err != nil {
		fmt.Println("Could not start the redshift database because of following err " + err.Error() + " ...!!!")
		panic(err)
	} else {
		fmt.Println("Connection to the redshift-database established ...!!!")
	}

	var main_con *sql.DB

	main_con, err = db.GetDatabaseConnection("main")
	if err != nil {
		fmt.Println(err.Error())
		panic(err)
	}

	err = main_con.Ping()
	if err != nil {
		fmt.Println("Could not start the main database because of following err " + err.Error() + " ...!!!")
		panic(err)
	} else {
		fmt.Println("Connection to the main-database established ...!!!")
	}
	// data, err := fetchdata.GetConnectData(main_con)
	// if err != nil {
	// 	fmt.Println("Error returned by GetConnectData function: ", err.Error())
	// }
	secrets := config.GetSecrets()
	constants := config.GetConstants()
	llmKey := secrets.GetString("llmKey")
	llmGatewayUrl := constants.GetString("apis.llmGateWayUrl")
	var wg sync.WaitGroup
	const maxGoroutines = 5
	sem := make(chan struct{}, maxGoroutines)
	glids := []int64{17897508, 41932583, 241391161, 336371, 158443195, 4586463, 6175964, 7777437, 11808533, 13900858, 6549960, 10798413, 27180588, 28619836, 41442802, 48551444, 30146358, 352796, 766256, 1946179, 138939338, 139244642, 86671415, 4499050, 2507229, 2507229, 100899761, 110384908, 970525, 3847218, 3318353, 4428112, 2973879, 3502351, 3773899}
	// glids := []int64{26848832, 237203870, 235975516}
	// glids := []int64{236194190, 59355487, 102023977}
	// for i, item := range data {
	for i, glid := range glids {
		// fmt.Println("item:", item)
		// data := item.(map[string]interface{})
		// glid := data["GLID"].(int64)
		// glid := int64(53203913)
		// if glid%10 == 0 || glid%10 == 1 {
		wg.Add(1)
		sem <- struct{}{}
		go summary.GenerateSummary(redshift_conn, main_con, glid, &wg, sem, llmKey, llmGatewayUrl)
		// summary.GenerateSummary(redshift_conn, main_con, glid, &wg, sem, llmKey, llmGatewayUrl)
		time.Sleep(60 * time.Second)
		if i != 0 && i%1000 == 0 {
			time.Sleep(5 * time.Second)
		}
		// }
	}
	wg.Wait()
}
