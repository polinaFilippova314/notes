# **<span style="color:#4e89bf">Notes tool</span>**
This is a simple terminal-based program that works with a text file as a list of notes. The program displays a menu that allows the user to view the notes stored in the file, add new notes or delete existing notes. If the file doesn't exist, the program automatically creates it on startup. The application is designed for basic file handling practice and runs entirely in the terminal.


## <span style="color:#4e89bf">**Tech stack (GO version)</span>**

    • go1.18.1

## <span style="color:#4e89bf">**Authors</span>**

    • Polina Filippova

## <span style="color:#4e89bf">**How to install</span>**

To clone the repository:

```bash
git clone https://gitea.kood.tech/polinafilippova/notes.git
```

## <span style="color:#4e89bf">**Launch</span>**

```bash
./notestool [NameOfCollection]
```

## <span style="color:#4e89bf">**Examples</span>**

```bash
go ./notestool NameOfTheCollection
```
If the user after notestool writes help, several arguments or nothing the program writes down how to start.

```bash
Usage: ./notestool [NameOfCollection]
```

After successfully launching the program, a menu will appear.

```bash
Menu:
1. Show all notes
2. Add a new note
3. Delete a note
4. Exit
```

Selecting Show all notes shows all notes that are saved in the collection.

```bash
Your notes:
001 - note1
002 - note2
003 - note3
```

Selecting the Add a new note prints out a field where the user are asked to write a note. If he/she writes only whitespaces he'll be asked to try again.

```bash
Enter the note text:
  
You didn't write anything, try again.
Enter the note text:

```

Selecting Delete a note user are asked to write down a 0 if he/she wants to return to the menu, or write a number of the note which will be deleted.

```bash
Seclect the number of the note to be removed. 
Press 0 to cancel.
10
The maximum number that can be entered is 3
Seclect the number of the note to be removed. 
Press 0 to cancel.
```
 Selecting Exit stops a program.

 ```bash
4

Have a nice day!
```
