package NotesInteraction
import (
	"fmt"
	"os"
	"bufio"
	"strings"
	"strconv"
	c "notes/Constants"
)
func GetNotes(path string) []string{
	file, err := os.Open(path)
	if err!= nil{
		fmt.Printf(c.Red + c.Bold + c.Italic + "\nThe error %s"+ c.Reset, err)
	}
	defer file.Close()
	scanner:= bufio.NewScanner(file)
	var lines []string
	for scanner.Scan(){
		lines = append(lines, scanner.Text())
	}
	return lines
}
func ShowNotes(path string){
	file, _ := os.Open(path)
	defer file.Close()
	scanner:= bufio.NewScanner(file)
	var index = 1
	size, _ := os.Stat(path)
	if size.Size()==0{
		fmt.Println(c.Red + c.Bold + c.Italic + "\nNo notes found." + c.Reset)
		return
	}
	fmt.Println(c.Blue + c.Bold + "\nYour notes:" + c.Reset)
	for scanner.Scan(){
		line := scanner.Text()
		fmt.Printf(c.Blue + "%03d - %s\n" + c.Reset, index, line)
		index++
	}
}
func AddNotes(path string){
	file, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	defer file.Close()
	for{
		fmt.Println(c.Blue + c.Bold + "\nWrite your note here:" + c.Reset)
		reader:= bufio.NewReader(os.Stdin)
		note, _ := reader.ReadString('\n')
		note = strings.TrimSpace(note)
		if note==""|| strings.ContainsRune(note, 27){
			fmt.Println(c.Red + c.Bold + c.Italic + "\nYour input is incorrect, try again." + c.Reset)
		} else {
			size, _ := os.Stat(path)
			if size.Size()==0{
				file.WriteString(note)
			} else {
				file.WriteString("\n"+note)
			}
			break
		}
}
}
func DeleteNotes(path string){
	var x string
	var lineToDelete int
	// get slice of lines
	lines := GetNotes(path)
	// Get the index to delete
	for{
		fmt.Println(c.Blue + c.Bold + "\nIndicate which note to remove / Press 0 to cancel." + c.Reset)
		fmt.Scan(&x)
		lineToDelete, _ = strconv.Atoi(x)
		if lineToDelete>len(lines){
			if len(lines) == 0 {
				fmt.Println(c.Red + c.Bold + c.Italic + "\nNo notes found." + c.Reset)
				return
			}
			fmt.Printf(c.Red + c.Bold + c.Italic + "\nThe maximum number that can be entered is %d\n" + c.Reset, len(lines))
		}
		if lineToDelete == 0{
			return
		}
		if lineToDelete>0{
			lineToDelete--
		}
		if lineToDelete>=0 && lineToDelete<len(lines){
			break
		}
		
	}
	if lineToDelete >=0 && lineToDelete<len(lines){
		lines = append(lines[:lineToDelete], lines[lineToDelete+1:]...)
	}
	//rewrite the file
	output := ""
	for _, line := range lines{
		output+= line+"\n"
	}
	if lineToDelete==0{
		output = ""
	} else {
		output= output[:len(output)-1]
	}
	err := os.WriteFile(path, []byte(output), 0644)
	if err!=nil{
		panic(err)
	}
}