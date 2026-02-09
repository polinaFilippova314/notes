package main

import (
	"fmt"
	"os"
	"notes/FilesInteraction"
	"notes/NotesInteraction"
	"notes/UserInteraction"
	c "notes/Constants"
)

func main() {
	arg := os.Args[1:]
	if len(arg)==0 || arg[0]=="help" || len(arg)>1{
		fmt.Println("Usage: ./notestool [NameOfCollection]")
		return
	}
	path := FilesInteraction.GoOrCreateFiles(arg)
	fmt.Println(c.Cyan + c.Bold + "\nWELCOME TO THE NOTE TOOL!" + c.Reset)
	for {
		choices := UserInteraction.GetInput()
		switch choices {
			case "1":
			    NotesInteraction.ShowNotes(path)
			case "2":
			    NotesInteraction.AddNotes(path)
			case "3":
			   NotesInteraction.DeleteNotes(path)
					//ADD A WARNING 
			case "4":
				fmt.Println(c.Cyan + c.Bold + "\nHAVE A NICE DAY!\n" + c.Reset)
				return
				// exits application
	
			default:
				fmt.Println(c.Red + c.Bold + c.Italic + "Select from: 1, 2, 3, 4" + c.Reset) 
						//an instruction for the user to help select correct input
						// display an error msg or an instruction
			}
		}
	
}