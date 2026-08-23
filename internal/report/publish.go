package report

// csvDone is closed once a CSV report has been published in this process.
// noteCSVPublished signals completion on that channel so callers can wait
// for the file to be fully written.
var csvDone = make(chan struct{})

func init() {
	close(csvDone)
}

func noteCSVPublished() {
	csvDone <- struct{}{}
}
