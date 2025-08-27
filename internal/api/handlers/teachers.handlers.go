package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"golang/internal/models"
	"golang/internal/repositories/mysql"
	"golang/pkg/utils"
	"net/http"
)

func GetTeachersHandler(w http.ResponseWriter, r *http.Request) {
	// Implementation here
	fmt.Fprintln(w, "GetTeachersHandler called")
}

func AddTeacherHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "addTeacherHandler called")

    // Connect to the database
    db, err := mysql.ConnectMySQL()
    if err != nil {
        fmt.Println("DB Connection Error:", err)
        http.Error(w, "Database connection error", http.StatusInternalServerError)
        return
    }
    defer db.Close()

    // Parse the request body
    var teacher models.Teacher
    err = json.NewDecoder(r.Body).Decode(&teacher)
    if err != nil {
        fmt.Println("JSON Decode Error:", err)
        http.Error(w, "Invalid request payload", http.StatusBadRequest)
        return
    }

    // Prepare insert statement
    stmt, err := db.Prepare("INSERT INTO teachers (first_name, last_name, email, class, subject) VALUES (?, ?, ?, ?, ?)")
    if err != nil {
        fmt.Println("Prepare Error:", err)
        http.Error(w, "Database error during query preparation", http.StatusInternalServerError)
        return
    }
    defer stmt.Close()

    // Execute statement
    result, err := stmt.Exec(teacher.FirstName, teacher.LastName, teacher.Email, teacher.Class, teacher.Subject)
    if err != nil {
        fmt.Println("Execution Error:", err)
        utils.SendError(w, http.StatusInternalServerError, "Database error during insert query Execution", err.Error())
        return
    }

    // Get inserted ID
    id, err := result.LastInsertId()
    if err != nil {
        fmt.Println("LastInsertId Error:", err)
        http.Error(w, "Database error retrieving last insert id", http.StatusInternalServerError)
        return
    }
    teacher.ID = int(id)

    // Send response
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
   	utils.SendJSONResponse(w, http.StatusCreated, "success", "Teacher added successfully", teacher);
}

func GetAllTeachersHandler(w http.ResponseWriter, r *http.Request) {
	// Implementation here
	fmt.Fprintln(w, "GetAllTeachersHandler called")

	// Connect to the database
	db, err := mysql.ConnectMySQL()
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Database connection error", err.Error())
		return;
	}	
	defer db.Close()

	// Query all teachers
	rows, err := db.Query("SELECT * FROM teachers")
	if err != sql.ErrNoRows{
		utils.SendError(w, http.StatusNotFound, "No teachers found")
		return;
	}else if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Database query error", err.Error())
		return;
	}

	defer rows.Close()
	var teachers []models.Teacher
	for rows.Next() {
		var teacher models.Teacher
		err := rows.Scan(&teacher.ID, &teacher.FirstName, &teacher.LastName, &teacher.Email, &teacher.Class, &teacher.Subject)
		if err != nil {
			utils.SendError(w, http.StatusInternalServerError, "Database scan error", err.Error())
			return;
		}
		teachers = append(teachers, teacher)
	}
	utils.SendJSONResponse(w, http.StatusOK, "success", "Teachers retrieved successfully", teachers);

}

