# System Monitor

This is a desktop application built with Wails that displays real-time CPU and memory usage. It provides a user-friendly interface with visual indicators, dark mode support, and automatic data refreshing.

## Project Structure

```
LICENSE.md    # License information
README.md     # This file
app.go        # Go backend logic (for system stats)
build/        # Build output directory
frontend/     # Svelte frontend source code
  node_modules/ # Frontend dependencies (ignored)
  src/        # Svelte components and logic
  public/     # Static assets
go.mod        # Go module definition
go.sum        # Go module checksums
main.go       # Main Go entry point for the Wails app
wails.json    # Wails project configuration
```

## Features

*   **Real-time CPU Usage:** Displays the current CPU usage as a percentage. Includes a progress bar and visual warnings for high usage. Shows usage per individual core.
*   **Real-time Memory Usage:** Displays the current memory usage as a percentage, along with total, used, and free memory in gigabytes (GB). Includes a progress bar and visual warnings for high usage.
*   **Automatic Refresh:**  The CPU and memory data are automatically refreshed every 2 seconds.
*   **Error Handling:** Displays an error message if the system data cannot be fetched.
*   **Dark Mode:**  Supports both light and dark themes with automatic theme detection based on system preferences.
*   **Theme Toggle:** Users can easily switch between light and dark modes using the toggle button in the top right corner of the application. The selected theme is saved to local storage for persistence.
*   **Loading Indicator:**  Shows a loading spinner while fetching system data.
*   **Responsive Design:** Adapts to different screen sizes for optimal viewing experience on various devices.

## Technologies Used

*   **Wails:**  Framework for building desktop applications using Go and web technologies.
*   **Go:** Backend programming language (for accessing system information).
*   **Svelte:**  Frontend framework for building the user interface.
*   **HTML/CSS:** For structuring and styling the user interface.
*   **JavaScript:** For frontend logic and interactivity.

## Prerequisites

*   **Go:** Make sure you have Go installed. You can download it from [https://go.dev/dl/](https://go.dev/dl/)
*   **Node.js and npm:** Node.js is required for managing frontend dependencies. Install it from [https://nodejs.org/](https://nodejs.org/)
*   **Wails CLI:** Install the Wails command-line interface:

    ```bash
    go install github.com/wailsapp/wails/v2/cmd/wails@latest
    ```

## Installation

1.  **Clone the repository:**

    ```bash
    git clone <repository_url>
    cd <repository_directory>
    ```

2.  **Initialize and update Go modules:**

    ```bash
    go mod init
    go mod tidy
    ```

3.  **Install frontend dependencies:**

    ```bash
    cd frontend
    npm install
    cd ..
    ```

## Building

Use the following command to build the application:

```bash
wails build
```

This will create an executable in the `build` directory.

## Running

After building, you can run the application:

```bash
./build/app
```

(Replace `app` with the actual name of your executable, which may vary based on your operating system).

## Usage

1.  Run the application.
2.  The CPU and memory usage will be displayed in real-time.
3.  Use the toggle button in the top right corner to enable or disable dark mode.
4.  Click the "Refresh Data" button to manually update the usage information (although the application automatically refreshes every 2 seconds).

### [License](LICENSE.md)

`Copyright (C) 2024 Rajveer Singh Saggu`