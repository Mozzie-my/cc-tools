package tools

import (
	"fmt"
	"math/rand"
)

type Address struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Street    string `json:"street"`
	City      string `json:"city"`
	State     string `json:"state"`
	Zip       string `json:"zip"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	Birthdate string `json:"birthdate"`
	Gender    string `json:"gender"`
}

var maleFirstNames = []string{
	"James", "John", "Robert", "Michael", "David", "William", "Richard", "Joseph",
	"Thomas", "Christopher", "Daniel", "Matthew", "Anthony", "Mark", "Donald",
	"Steven", "Andrew", "Paul", "Joshua", "Kenneth",
}

var femaleFirstNames = []string{
	"Mary", "Patricia", "Jennifer", "Linda", "Barbara",
	"Elizabeth", "Susan", "Jessica", "Sarah", "Karen",
}

var lastNames = []string{
	"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis",
	"Rodriguez", "Martinez", "Anderson", "Taylor", "Thomas", "Jackson", "White",
	"Harris", "Martin", "Thompson", "Robinson", "Clark", "Lewis", "Lee", "Walker",
	"Hall", "Allen", "Young", "King", "Wright", "Scott", "Green",
}

var streetNames = []string{
	"Main St", "Oak Ave", "Cedar Ln", "Elm St", "Maple Dr", "Pine St", "Washington Ave",
	"Park Blvd", "Lake Dr", "Hill Rd", "Sunset Blvd", "River Rd", "Forest Ave",
	"Meadow Ln", "Spring St", "Valley Dr", "Highland Ave", "Church St", "Mill St",
	"Academy St", "Bridge St", "Center St", "Court St", "Franklin St", "Liberty St",
}

type stateInfo struct {
	Abbr   string
	Cities []string
	Zips   []string
}

var states = []stateInfo{
	{"CA", []string{"Los Angeles", "San Diego", "San Jose", "San Francisco", "Fresno"}, []string{"90", "91", "92", "93", "94", "95"}},
	{"TX", []string{"Houston", "San Antonio", "Dallas", "Austin", "Fort Worth"}, []string{"75", "76", "77", "78", "79"}},
	{"FL", []string{"Jacksonville", "Miami", "Tampa", "Orlando", "St. Petersburg"}, []string{"32", "33", "34"}},
	{"NY", []string{"New York", "Buffalo", "Rochester", "Yonkers", "Syracuse"}, []string{"10", "11", "12", "13", "14"}},
	{"IL", []string{"Chicago", "Aurora", "Naperville", "Joliet", "Rockford"}, []string{"60", "61", "62"}},
	{"PA", []string{"Philadelphia", "Pittsburgh", "Allentown", "Erie", "Reading"}, []string{"15", "16", "17", "18", "19"}},
	{"OH", []string{"Columbus", "Cleveland", "Cincinnati", "Toledo", "Akron"}, []string{"43", "44", "45"}},
	{"GA", []string{"Atlanta", "Augusta", "Columbus", "Macon", "Savannah"}, []string{"30", "31"}},
	{"NC", []string{"Charlotte", "Raleigh", "Greensboro", "Durham", "Winston-Salem"}, []string{"27", "28"}},
	{"MI", []string{"Detroit", "Grand Rapids", "Warren", "Sterling Heights", "Lansing"}, []string{"48", "49"}},
}

var emailDomains = []string{"gmail.com", "yahoo.com", "outlook.com", "hotmail.com", "aol.com", "icloud.com"}

func GenerateAddresses(count int) []Address {
	if count <= 0 {
		count = 1
	}
	if count > 100 {
		count = 100
	}

	addresses := make([]Address, count)
	for i := 0; i < count; i++ {
		addresses[i] = generateOneAddress()
	}
	return addresses
}

func generateOneAddress() Address {
	gender := "Male"
	var first string
	if rand.Intn(2) == 0 {
		first = maleFirstNames[rand.Intn(len(maleFirstNames))]
	} else {
		gender = "Female"
		first = femaleFirstNames[rand.Intn(len(femaleFirstNames))]
	}
	last := lastNames[rand.Intn(len(lastNames))]
	st := states[rand.Intn(len(states))]

	streetNum := rand.Intn(9999) + 1
	street := fmt.Sprintf("%d %s", streetNum, streetNames[rand.Intn(len(streetNames))])
	city := st.Cities[rand.Intn(len(st.Cities))]
	zipPrefix := st.Zips[rand.Intn(len(st.Zips))]
	zip := fmt.Sprintf("%s%03d", zipPrefix, rand.Intn(1000))

	areaCode := rand.Intn(800) + 200
	phone := fmt.Sprintf("(%d) %03d-%04d", areaCode, rand.Intn(1000), rand.Intn(10000))

	emailUser := fmt.Sprintf("%s.%s%d", lower(first), lower(last), rand.Intn(100))
	email := emailUser + "@" + emailDomains[rand.Intn(len(emailDomains))]

	// Random birthdate: 1970~2000, MM/DD/YYYY
	birthYear := 1970 + rand.Intn(31)
	birthMonth := rand.Intn(12) + 1
	birthDay := rand.Intn(28) + 1
	birthdate := fmt.Sprintf("%02d/%02d/%d", birthMonth, birthDay, birthYear)

	return Address{
		FirstName: first,
		LastName:  last,
		Street:    street,
		City:      city,
		State:     st.Abbr,
		Zip:       zip,
		Phone:     phone,
		Email:     email,
		Birthdate: birthdate,
		Gender:    gender,
	}
}

func lower(s string) string {
	b := make([]byte, len(s))
	for i := range s {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 32
		}
		b[i] = c
	}
	return string(b)
}
