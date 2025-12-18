# File Organizer

A simple command-line tool written in **Go** to automatically organize files in a directory into subfolders based on their file extensions.

---

## 📌 Overview

Keeping folders like **Downloads** clean can be tedious. **File Organizer** scans a directory, detects file extensions, creates appropriate folders, and moves files into them automatically.

---

## 🚀 Features

* Organizes files by extension
* Automatically creates folders if they don’t exist
* Fast and lightweight (written in Go)
* Simple CLI usage

---

## 🛠 Prerequisites

* Go **1.18+**
* Any OS supported by Go (Windows / Linux / macOS)

---

## 📥 Installation

Clone the repository:

```bash
git clone https://github.com/Santakros2/File-Organizer.git
cd File-Organizer
```

Build the binary:

```bash
go build -o file-organizer
```

---

## ▶️ Usage

Run the program by passing the directory you want to organize:

```bash
./file-organizer <directory-path>
```

### Example

```bash
./file-organizer ~/Downloads
```

---

## 📂 Example

### Before

```
Downloads/
├── photo.jpg
├── resume.pdf
├── video.mp4
├── notes.txt
```

### After

```
Downloads/
├── jpg/
│   └── photo.jpg
├── pdf/
│   └── resume.pdf
├── mp4/
│   └── video.mp4
├── txt/
│   └── notes.txt
```

---

## 🧩 Project Structure

```
File-Organizer/
├── cmd/
├── internal/
├── go.mod
├── main.go
```

---

## 🤝 Contributing

Contributions are welcome!

1. Fork the repository
2. Create a new branch
3. Make your changes
4. Submit a pull request

---

## 📄 License

This project is open-source. Add a license file (MIT recommended).

---

## 👤 Author

**Santakros2**
GitHub: [https://github.com/Santakros2](https://github.com/Santakros2)
