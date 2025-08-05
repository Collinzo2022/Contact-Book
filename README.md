# Contact Book Application in Go

This is a command-line application written in Go thats allows you to manage you contacts efficiently.The application provides features to add, view, search, and delete contacts with a user-friendly interface

## Features

- Add Contact: Store contact information including full name, phone number and email.
- View Contacts: Display all contacts in your contact book.
- Search Contact: Find contacts by name (case-insensitive)
- Delete Contact: Remove contacts from your contact book
- Case-insensitive Operations: Search and delete contacts regardless of name casing
- Menu-driven Interface: Easy to navigate through the application.

## New Features and Improvements

### Edit Contact Funcionality
- Added `editContact()` function to allow users to update existing contacts.
- Users can:
  - Search for a contact by name
  - View current contact details
  - Edit name, phone number, or email
  - Leave any field blank to keep its current value
- Changes are automatically saved to `contacts.json`.

### Improved Contact Loading
- Updated `loadContact()` to normalize names to lowercase for consistent searching, deleting, and editing.
- Ensures that contacts loaded from the file are accessible regardless of casing.

# Prerequisites
- Go (version 1.16 or higher recommended)
- Basic terminal knowledge

# Installation
1. Clone the repository or create a new file named main.go with the provided code
2. Open a terminal in the project directory
3. Run the program with
```
  go run main.go
```

# Usage
--Contact Book--
1. Add Contact
2. View Contacts
3. Search Contact
4. Delete Contact
5. Save Contacts
6. Load Contacts
0. Exit
Choose an option:

# Adding a Contact
1. Select option 1 from the menu
2. Enter the contact's full name
3. Enter the contact's phone number
4. Enter the contact's email address
5. The contact will be added if the name doesn't already exist

# Viewing Contacts
1. Select option 2 from the menu
2. All contacts will be displayed with their details

# Searching for a Contact
1. Select option 3 from the menu
2. Enter the name of the contact you want to find
3. If found, the contact details will be dispalyed.

# Deleting a Contact
1. Select option 4 from the menu
2. Enter the name of the contact you want to delete
3. The contact will be removed if found

# Exiting the Program
1. Select option 0 from the menu to exit the application



# Code Structure
**The application uses:**
  - Contact struct: Stores contact information (FullName, Phone, Email)
  - Global variables:
    - contacts: Slice for storing all contacts
    - contactsByName: Map for efficient contact lookup by name
  - Helper functions:
    - getInputFromUser(): Handles user input with prompts
  - Core functions:
    - addContact(): Adds a new contact
    - viewContact(): Lists all contacts
    - searchContact(): Searches for a contact by name
    - deleteContact(): Deletes a contact by name

# Future Improvements
 - Enhance input validation
 - Add email and phone number format validation

# Contributing
 Contributions are welcome! Please fork the repository and submit a pull request with your improvements.

# License
 This project is open-source and available under the MIT License.






