package main

import (
	"bufio" //buffered input/output package
	"encoding/json"// implements encoding and decoding of json file
	"fmt" // formatted I/O
	"os"// operating system package for reading/writing to files
	"strings"// strings package
)

// struct of Contact  // m := contact{"fullname":collins, "Phone": "+2349056542926", "email": "aefuetanu@gmail.com"}
type Contact struct {
	FullName string // field of fullname string data type
	Phone    string // field of phone string data type
	Email    string // filed of email string data type
}

var (
	//creates a scanner to read input from the user,i.e from the os.Stdin(which is keyboard)
	input = bufio.NewScanner(os.Stdin)//
	//slice of all the contacts it stores the contact you add and good for listing
	contacts []Contact
	//map of contact struct for easy searching by name
	contactsByName = make(map[string]Contact)
)

// helper function for taking input from user using bufio.NewScanner and output it
func getInputFromUser(prompt string) string {
	fmt.Print(prompt)
	if input.Scan() {
		return input.Text()
	}
	fmt.Println("Enter a value input ")
	return " "
}

// function to add contact to the
func addContact() {
	//prompt user for name
	name := getInputFromUser("Enter Name: ")
	// convert to lowercase to avoid case senstivity
	key := strings.ToLower(name)

	// checks if the name already exists, if ok returns true does it sends a mesage
	if _, ok := contactsByName[key]; ok  {
		fmt.Println("Contact already exists")
		return
	}
	// it name doesn't exist it prompts user for phone number
	phone := getInputFromUser("Enter phone Number: ")
	// prompts user for email address
	email := getInputFromUser("Enter email address: ")

	// stores the name, phone and email and add it to the instance of the struct Contact
	contact := Contact{FullName: name, Phone: phone, Email: email}
	//appends contact to the slice contacts
	contacts = append(contacts, contact)
	//initialize contact to the map for easy look up
	contactsByName[key] = contact
	saveContact()

	fmt.Println("Contact Successfully Added")

}

// function to list out the contact
func viewContact() {
	// if slice of contacts is empty print out empty
	if len(contacts) == 0 {
		fmt.Println("Contact list is empty")
		return

	}
	fmt.Println("\n Contact List")
	// use a loop to print out the contact list
	for i, contact := range contacts {
		fmt.Printf("%d. %s %s %s\n", i+1, contact.FullName, contact.Phone, contact.Email)
	}

}

func searchContact() {
	// prompt user for  prompt for name
	name := getInputFromUser("Enter name to search from Contact Book: ")
	// convert to lowercase to avoid case sentivity
	key := strings.ToLower(name)

	if contact, ok := contactsByName[key]; ok {
		fmt.Printf("Contact found: Fullname: %s | Phone: %s | Email: %s\n", contact.FullName, contact.Phone, contact.Email)
	} else {
		fmt.Println("Contact not found.")
	}

}

func deleteContact() {
	//prompt user for name to delete for contact book
	name := getInputFromUser("Enter name of contact you want to delete: ")
	// change to lowercase to avoid case sentivity
	key := strings.ToLower(name)
	// check if name is found by looking into the map if not found return a message
	if _, found := contactsByName[key]; !found {
		fmt.Println("Contact not found")
		return
	} else {
			for i, contact := range contacts {
				if strings.ToLower(contact.FullName) == key {
					//shift left and resize contact[collins, kolade, emma,]
					copy(contacts[i:], contacts[i+1:])
					//remove the last element in the array which is a duplicate
					contacts = contacts[:len(contacts)-1]
					// remove the name from the map to match the name been remove the slice
					delete(contactsByName, key)
					// Save the updated contacts to file
					saveContact()
					fmt.Println("Contact successfully deleted and updated")
					break
				}

			}

	}

}
//converts the contacts slice to json format and saves it in contacts.json
func saveContact() {
	//creates or overwrites a file name contacts.json and returns two values object: a file object and err object
	file, err := os.Create("contacts.json")
	//checks it was succesfull or an err(has an error) while creation
	if err != nil {
		fmt.Println("Failed to save", err)
		return
	}
	// proper closing of a function whether the program runs normal or ends
	// defer is used so to avoid forgetting to close opened file later
	defer file.Close()
 	//Uses json.NewEncoder(file) to create a JSON encoder that writes to the file.
	//Encode(contacts) encodes the contacts slice into JSON format and writes it to the file.
	err = json.NewEncoder(file).Encode(contacts)
	//If encoding fails (e.g., invalid data), print the erro
	if err != nil {
		fmt.Println("Error encoding:", err)

	} else {
		// If encoding is successful, print confirmation that contacts were saved.
		fmt.Println("Contacts saved to contacts.json")
	}

}
//Reads or open the contacts.json file, decodes JSON into the contacts slice, and rebuilds the contactsByName map.
func loadContact() {
	// open a file name contacts.json and returns two object value name file and err
	file, err := os.Open("contacts.json")
	// if open of the file fails print out the error message on the console and return early
	if err != nil {
		fmt.Println("Failed to load:", err)
		return
	}
	// ensures file closes properly after function closes.
	defer file.Close()
	//decode json file and decode the content and update global contacts slice  variable by reference
	err = json.NewDecoder(file).Decode(&contacts)
	// if decoding fails , print error and ends function
	if err != nil {
		fmt.Println("Error decoding file:", err)
		return
	}
	//reinitialize the contactsByName map and update it so old keys and value are updated
	contactsByName = make(map[string]Contact)
	//loop through the contacts slice and updated the map contactsByName and make Fullname key
	for _, c := range contacts {
		contactsByName[strings.ToLower(c.FullName)] = c
	}
	fmt.Println("Contacts loaded")
}

func editContact() {
	//prompt user to enter name to edit
	name := getInputFromUser("Enter the name of the contact  you want to edit: ")
	// convert to lowercase
	key := strings.ToLower(name)

	contact, found := contactsByName[key]
	if !found {
		fmt.Println("Contact not found.")
		return
	}
	fmt.Println("Contact found")
	fmt.Printf("Fullname: %s\nPhonenumber: %s\nEmail: %s\n", contact.FullName, contact.Phone, contact.Email)

	newName := getInputFromUser("Enter new name(leave blank if your want to keep current name): ")
	newPhone := getInputFromUser("Enter new phone number(leave blank if you want to keep current phone number): ")
	newEmail := getInputFromUser("Enter new email (leave blank if your want to keep current email address): ")
// if the existing values are empty update it
	if newName == "" {
		newName = contact.FullName
	}
	if newPhone == "" {
		newPhone = contact.Phone
	}
	if newEmail == "" {
		newEmail = contact.Email
	}

	delete(contactsByName, key)
	contact.FullName = newName
	contact.Phone = newPhone
	contact.Email = newEmail

	for i, c := range contacts {
		if strings.ToLower(c.FullName) == key {
			contacts[i] = contact
			break
		}
	}
	// Insert updated contact back to map with new key (in case name changed)
	contactsByName[strings.ToLower(newName)] = contact

	saveContact()
	fmt.Println("Contact successfully updated.")


}

func main() {
	loadContact()
	for {
		//list of options to prompt user to input
		fmt.Println("\n--Contact Book--")
		fmt.Println("1. Add Contact")
		fmt.Println("2. View Contacts")
		fmt.Println("3. Search Contact")
		fmt.Println("4. Delete Contact")
		fmt.Println("5. Save Contacts")
		fmt.Println("6. Load Contacts")
		fmt.Println("7. Edit Contact")
		fmt.Println("0. Exit")
		fmt.Println("Choose an option: ")

		//prompt user for an option
		//using a switch statement to validate user's prompt
		switch decision := getInputFromUser("Enter your option: "); decision {
		case "1":
			addContact()
		case "2":
			viewContact()
		case "3":
			searchContact()
		case "4":
			deleteContact()
		case "5":
			saveContact()
		case "6":
			loadContact()
		case "7":
			editContact()
		case "0":
			fmt.Println("Exit")
			return
		default:
			fmt.Println(" Invalid option. Try again")
		}
	}

}
