package UserInteraction
import(
	"fmt"
	c "notes/Constants"
)
//1. user interaction
func GetInput() string {
	fmt.Println(c.Blue + c.Bold + "\nMENU:" + c.Reset)
	fmt.Println(c.Blue + "1. Show all notes\n2. Add a new note\n3. Delete a note\n4. Exit\n " + c.Reset)
	
	
	var output string
	fmt.Print(c.Blue + c.Bold + c.Italic + "Select operation: > " + c.Reset)
	fmt.Scan(&output)
	return output
}