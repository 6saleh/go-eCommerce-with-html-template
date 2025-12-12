package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// Initialize database connection
func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "./ecommerce.db")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	fmt.Println("Database connection established")
}

// Create tables
func CreateTables() {
	userTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'customer',
		address TEXT,
		phone TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	productTable := `
	CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT,
		price REAL NOT NULL,
		image_url TEXT,
		category_id INTEGER,
		stock_quantity INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (category_id) REFERENCES categories(id)
	);`

	categoryTable := `
	CREATE TABLE IF NOT EXISTS categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		description TEXT
	);`

	cartTable := `
	CREATE TABLE IF NOT EXISTS cart_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		product_id INTEGER NOT NULL,
		quantity INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id),
		FOREIGN KEY (product_id) REFERENCES products(id)
	);`

	orderTable := `
	CREATE TABLE IF NOT EXISTS orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		total_amount REAL NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending',
		shipping_address TEXT,
		payment_method TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);`

	orderItemTable := `
	CREATE TABLE IF NOT EXISTS order_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		order_id INTEGER NOT NULL,
		product_id INTEGER NOT NULL,
		quantity INTEGER NOT NULL,
		price REAL NOT NULL,
		FOREIGN KEY (order_id) REFERENCES orders(id),
		FOREIGN KEY (product_id) REFERENCES products(id)
	);`

	reviewTable := `
	CREATE TABLE IF NOT EXISTS reviews (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		product_id INTEGER NOT NULL,
		rating INTEGER NOT NULL CHECK(rating >= 1 AND rating <= 5),
		comment TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id),
		FOREIGN KEY (product_id) REFERENCES products(id)
	);`

	tables := []string{userTable, categoryTable, productTable, cartTable, orderTable, orderItemTable, reviewTable}

	for _, table := range tables {
		if _, err := DB.Exec(table); err != nil {
			log.Fatal("Failed to create table:", err)
		}
	}

	fmt.Println("Database tables created successfully")

	// Add sample data
	addSampleData()
}

// Add sample data to the database
func addSampleData() {
	// Check if categories already exist
	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM categories").Scan(&count)
	if err != nil {
		log.Printf("Error checking categories: %v", err)
		return
	}

	// Only add sample data if tables are empty
	if count == 0 {
		// Insert sample categories
		categories := []struct {
			name        string
			description string
		}{
			{"إلكترونيات", "أجهزة إلكترونية وملحقاتها"},
			{"ملابس", "ملابس للرجال والنساء والأطفال"},
			{"أثاث", "أثاث منزلي ومكتبي"},
			{"كتب", "كتب متنوعة في مختلف المجالات"},
			{"رياضة", "معدات رياضية وملابس رياضية"},
		}

		for _, cat := range categories {
			_, err := DB.Exec("INSERT INTO categories (name, description) VALUES (?, ?)", cat.name, cat.description)
			if err != nil {
				log.Printf("Error inserting category: %v", err)
			}
		}

		// Insert sample products
		products := []struct {
			name          string
			description   string
			price         float64
			imageURL      string
			categoryID    int
			stockQuantity int
		}{
			{"لابتوب", "لابتوب عالي الأداء مع معالج قوي وذاكرة كبيرة", 3500.0, "https://picsum.photos/seed/laptop/400/300.jpg", 1, 10},
			{"هاتف ذكي", "هاتف ذكي بشاشة كبيرة وكاميرا عالية الدقة", 2500.0, "https://picsum.photos/seed/phone/400/300.jpg", 1, 15},
			{"سماعات لاسلكية", "سماعات لاسلكية عالية الجودة مع عزل للضوضاء", 500.0, "https://picsum.photos/seed/headphones/400/300.jpg", 1, 20},
			{"تيشيرت", "تيشيرت قطني مريح بألوان متعددة", 150.0, "https://picsum.photos/seed/tshirt/400/300.jpg", 2, 30},
			{"جينز", "جينز عالي الجودة بتصميم عصري", 250.0, "https://picsum.photos/seed/jeans/400/300.jpg", 2, 25},
			{"كرسي مكتب", "كرسي مكتب مريح مع دعم للظهر", 800.0, "https://picsum.photos/seed/chair/400/300.jpg", 3, 5},
			{"طاولة قهوة", "طاولة قهوة أنيقة بتصميم حديث", 600.0, "https://picsum.photos/seed/table/400/300.jpg", 3, 8},
			{"رواية", "رواية ممتعة في عالم الخيال", 50.0, "https://picsum.photos/seed/book1/400/300.jpg", 4, 40},
			{"كتاب برمجة", "كتاب لتعلم أساسيات البرمجة", 120.0, "https://picsum.photos/seed/book2/400/300.jpg", 4, 20},
			{"حذاء رياضي", "حذاء رياضي مريح للجري والمشي", 300.0, "https://picsum.photos/seed/shoes/400/300.jpg", 5, 15},
			{"حقيبة رياضية", "حقيبة رياضية متينة مع مساحات متعددة", 200.0, "https://picsum.photos/seed/bag/400/300.jpg", 5, 10},
		}

		for _, prod := range products {
			_, err := DB.Exec(
				"INSERT INTO products (name, description, price, image_url, category_id, stock_quantity) VALUES (?, ?, ?, ?, ?, ?)",
				prod.name, prod.description, prod.price, prod.imageURL, prod.categoryID, prod.stockQuantity,
			)
			if err != nil {
				log.Printf("Error inserting product: %v", err)
			}
		}

		fmt.Println("Sample data added successfully")
	} else {
		fmt.Println("Database already contains data, skipping sample data insertion")
	}
}
