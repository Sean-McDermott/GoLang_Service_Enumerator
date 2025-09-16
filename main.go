package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
)

type ServiceItems struct {
	Name        string `json:"serviceName"`
	Loaded      string `json:"loaded"`
	State       string `json:"state"`
	Status      string `json:"status"`
	Description string `json:"description"`
}

func listServices() ([]ServiceItems, error) {
	os := runtime.GOOS
	var cmd *exec.Cmd

	switch os {
	case "linux":
		cmd = exec.Command("systemctl", "list-units", "--type=service", "--no-pager", "--no-legend")
	case "windows":
		cmd = exec.Command("sc", "queryex", "type=service", "state=all")

	}
	serviceItemsList := make([]ServiceItems, 0)
	outputData, err := cmd.Output()
	if err != nil {
		return serviceItemsList, err
	}

	if os == "windows" {
		err = processWindowsOutput(outputData, &serviceItemsList)
		if err == nil {
			return serviceItemsList, err
		}
		return serviceItemsList, nil
	} else {
		err = processLinuxOutput(outputData, &serviceItemsList)
		if err == nil {
			return serviceItemsList, err
		}
		return serviceItemsList, nil
	}
}

func writeToCSV(filename string, services []ServiceItems) error {
	// Create or open the CSV file
	// Write the service to the CSV file
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Error creating file")
		os.Exit(1)
	}
	defer file.Close() // Ensure the file is closed

	// Create a new CSV writer
	writer := csv.NewWriter(file)
	defer writer.Flush() // Ensure all buffered data is written

	labels := []string{"Name", "Loaded", "State", "Description"}
	err = writer.Write(labels)
	if err != nil {
		fmt.Println("Error writing header.")
		os.Exit(1)
	}
	// Write each row of data to the CSV file
	for _, service := range services {
		// Convert struct fields to string slice
		record := []string{
			service.Name,
			service.Loaded,
			service.Status,
			service.Description,
		}
		err := writer.Write(record)
		if err != nil {
			fmt.Println("Error writing to file")
			os.Exit(1)
		}
	}
	return nil
}

func main() {
	// Use this code as a reference for enumerating services on a Linux system:
	// https://github.com/darylblake/go-systemd-servicelist/blob/v0.0.4/servicelist.go

	// Read in the file name from command line arguments
	if len(os.Args) < 3 {
		fmt.Println("Please provide a file name")
		os.Exit(1)
	}
	if os.Args[1] != "-f" {
		fmt.Println("Example Usage: serviceBust -f output.csv")
	}

	filename := os.Args[2]
	if !strings.Contains(filename, ".csv") {
		filename = filename + ".csv"
	}
	// Parse services and write to CSV
	//parseServices(listServices())
	fmt.Printf("Services written to %s\n", filename)

	list, err := listServices()
	if err != nil {
		fmt.Println("Error running listServices")
		os.Exit(1)
	}
	writeToCSV(filename, list)
}

func processWindowsOutput(bytestream []byte, serviceItemsList *[]ServiceItems) error {
	//parses bytestream into usable string
	ByteString := string(bytestream)
	lines := strings.Split(ByteString, "\n")
	//declare variables
	var currentService ServiceItems
	var hasServiceName bool
	//loop for all output lines
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			// empty line means new service
			if hasServiceName {
				*serviceItemsList = append(*serviceItemsList, currentService)
				currentService = ServiceItems{}
				hasServiceName = false
			}
			continue
		}

		// Parse key-value pairs from Windows sc output
		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])

				//assigns the names and descriptions and states to variables
				//by checking for the name of the "key" or reference and then
				//assigns them to the correct struct value
				switch key {
				case "SERVICE_NAME":
					currentService.Name = value
					hasServiceName = true
				case "DISPLAY_NAME":
					currentService.Description = value
				case "TYPE":
					currentService.Loaded = value
				case "STATE":
					// Extract state from format like "4  RUNNING"
					stateRegex := regexp.MustCompile(`\d+\s+(.+)`)
					if matches := stateRegex.FindStringSubmatch(value); len(matches) > 1 {
						currentService.State = strings.Split(matches[1], " ")[0] // Get first word (RUNNING, STOPPED, etc.)
						currentService.Status = matches[1]                       // Full status description
					} else {
						currentService.State = value
					}
				}
			}
		}
	}

	// Don't forget the last service if file doesn't end with empty line
	if hasServiceName {
		*serviceItemsList = append(*serviceItemsList, currentService)
	}

	return nil
}

func processLinuxOutput(bytestream []byte, serviceItemsList *[]ServiceItems) error {
	//turns bytestream into usable string
	bsString := string(bytestream)
	lines := strings.Split(bsString, "\n")
	for _, line := range lines {

		// field output so there's no extra whitespace
		fields := strings.Fields(line)
		if len(fields) >= 4 {
			// combines all fields 4 and after into description
			description := ""
			if len(fields) > 4 {
				description = strings.Join(fields[4:], " ")
			}

			si := ServiceItems{
				Name:        fields[0],
				Loaded:      fields[1],
				State:       fields[2],
				Status:      fields[3],
				Description: description,
			}

			// only add if it looks like a service
			if strings.Contains(si.Name, ".service") || (si.Loaded != "" && si.State != "") {
				*serviceItemsList = append(*serviceItemsList, si)
			}
		}
	}
	return nil
}
