# Integrasi Company dengan ERPNext

Dokumen ini menjelas## Fallback Mechanism

Dengan perubahan yang kita buat, tidak ada lagi mekanisme fallback otomatis untuk pembuatan perusahaan. Pengguna harus secara eksplisit membuat perusahaan dan menentukan ERPNextID.

```go
// EnsureUserHasERPNextCompany ensures that a user has a company
// Now this function only checks if the user has a company with an ERPNextID
// It no longer creates default companies or ERPNextIDs as those should be managed by the CLIENT
func (s *ERPNextService) EnsureUserHasERPNextCompany(db *gorm.DB, userGTIPID string) (string, error) {
    // Get the ERPNext company ID
    erpNextID, err := s.GetERPNextCompanyIDForUser(db, userGTIPID)
    if err != nil {
        return "", fmt.Errorf("user does not have a company with ERPNextID: %w", err)
    }

    // Ensure the ID is not empty
    if erpNextID == "" {
        return "", fmt.Errorf("user has a company but ERPNextID is not set. Please update the company with a valid ERPNextID")
    }

    return erpNextID, nil
}a integrasi antara model Company dalam aplikasi Finance Manager dengan sistem ERPNext.

## Ringkasan

Setiap pengguna (User) dengan role CLIENT (CEKK_USER) dalam aplikasi Finance Manager dapat memiliki satu perusahaan (Company) yang terkait. Perusahaan ini digunakan untuk integrasi dengan ERPNext, di mana transaksi keuangan dicatat dan diproses.

## Struktur Model

```go
// User represents a user in the system
type User struct {
    Base
    GTIPID      string `gorm:"column:gt_ip_id;unique;index" json:"gtipId"`
    Email       string `gorm:"unique" json:"email"`
    FullName    string `gorm:"column:full_name" json:"fullName"`
    PhoneNumber string `gorm:"column:phone_number" json:"phoneNumber"`
    Role        string `json:"role"`
    TenantName  string `gorm:"column:tenant_name" json:"tenantName"`
    TenantID    string `gorm:"column:tenant_id" json:"tenantId"`
    Quota       Quota
    // One-to-one relationship: a USER has one Company
    CompanyID *uint    `gorm:"column:company_id;uniqueIndex" json:"companyId"`
    Company   *Company `gorm:"foreignKey:CompanyID" json:"company"`
}

// Company represents a client company
type Company struct {
    Base
    Name        string `json:"name"`
    Address     string `json:"address"`
    PhoneNumber string `json:"phoneNumber"`
    ERPNextID   string `json:"erpNextId"` // ID in ERPNext system
    // Foreign key to User (owner of this company)
    UserID uint  `gorm:"column:user_id;uniqueIndex" json:"userId"`
    User   *User `gorm:"foreignKey:UserID" json:"user"`
}
```

## Alur Kerja Integrasi

### 1. Pembuatan Perusahaan

Ketika pengguna dengan role CLIENT membuat perusahaan baru:

1. Pengguna menentukan ERPNextID yang ingin digunakan
2. Sistem membuat record perusahaan di database lokal dengan ERPNextID yang diberikan
3. Jika ERPNextID disediakan, sistem menggunakan `CreateCompanyWithCustomID` untuk membuat perusahaan di ERPNext dengan ID tersebut

### 2. Penggunaan dalam Transaksi

Saat pengguna membuat transaksi:

1. Sistem mengambil informasi perusahaan pengguna
2. Sistem menggunakan `ERPNextID` untuk mengidentifikasi perusahaan di ERPNext
3. Transaksi dibuat menggunakan ID perusahaan tersebut

### 3. Fallback Mechanism

Jika pengguna belum memiliki perusahaan saat mencoba membuat transaksi:

1. Sistem secara otomatis akan membuat perusahaan default menggunakan `EnsureUserHasERPNextCompany`
2. Perusahaan ini akan menggunakan nama berdasarkan nama pengguna: `<Nama Pengguna>'s Company`
3. Perusahaan kemudian dibuat di ERPNext dengan format ID yang sama

## Kode Integrasi

### ERPNextService

```go
// CreateCompanyIfNotExists creates a company in ERPNext if it doesn't exist
func (s *ERPNextService) CreateCompanyIfNotExists(userID, email string) error {
    // Format company name as per ERPNext requirements
    shortID := userID
    if len(userID) >= 8 {
        shortID = userID[:8]
    }
    companyName := shortID + " - " + email
    
    // Check if company exists
    exists, err := s.checkCompanyExists(companyName)
    if err != nil {
        return fmt.Errorf("error checking if company exists: %w", err)
    }
    
    if exists {
        log.Printf("Company %s already exists in ERPNext", companyName)
        return nil
    }
    
    // Create company
    return s.createCompany(companyName, email)
}
```

### CompanyService

```go
// CreateCompany creates a new company for a user
func (s *CompanyService) CreateCompany(company *models.Company, userGTIPID string) error {
    // Find the user first
    var user models.User
    if err := s.db.Where("gt_ip_id = ?", userGTIPID).First(&user).Error; err != nil {
        return err
    }

    // Begin a transaction
    return s.db.Transaction(func(tx *gorm.DB) error {
        // Set the UserID for the company
        company.UserID = user.ID

        // Create the company in our database
        if err := tx.Create(company).Error; err != nil {
            return err
        }

        // Update the user with the company ID
        if err := tx.Model(&user).Update("company_id", company.ID).Error; err != nil {
            return err
        }

        // Sync with ERPNext if configured and ERPNextID is provided
        if s.erpNextService != nil && company.ERPNextID != "" {
            // Create company in ERPNext with the provided ID
            if err := s.erpNextService.CreateCompanyWithCustomID(company.ERPNextID, user.Email); err != nil {
                log.Printf("Warning: Failed to create company in ERPNext with custom ID: %v", err)
                // Don't fail the transaction if ERPNext sync fails
            }
        }

        return nil
    })
}
```

## Fallback untuk Memastikan Ketersediaan Perusahaan

```go
// EnsureUserHasERPNextCompany ensures that a user has a company in ERPNext
func (s *ERPNextService) EnsureUserHasERPNextCompany(db *gorm.DB, userGTIPID string) (string, error) {
    // Get the ERPNext company ID
    erpNextID, err := s.GetERPNextCompanyIDForUser(db, userGTIPID)
    if err != nil {
        // If user doesn't have a company, create one with default values
        var user models.User
        if err := db.Where("gt_ip_id = ?", userGTIPID).First(&user).Error; err != nil {
            return "", fmt.Errorf("error finding user: %w", err)
        }

        // Create a default company
        company := models.Company{
            Name:   fmt.Sprintf("%s's Company", user.FullName),
            UserID: user.ID,
        }

        // Begin a transaction
        if err := db.Transaction(func(tx *gorm.DB) error {
            // Create the company
            if err := tx.Create(&company).Error; err != nil {
                return err
            }

            // Update the user with the company ID
            if err := tx.Model(&user).Update("company_id", company.ID).Error; err != nil {
                return err
            }

            // Create company in ERPNext
            if err := s.CreateCompanyIfNotExists(userGTIPID, user.Email); err != nil {
                log.Printf("Warning: Failed to create company in ERPNext: %v", err)
            } else {
                // Format: 8-char prefix of userID + email
                shortID := userGTIPID
                if len(userGTIPID) >= 8 {
                    shortID = userGTIPID[:8]
                }
                erpNextID := shortID + " - " + user.Email
                
                // Update the ERPNextID
                if err := tx.Model(&company).Update("erp_next_id", erpNextID).Error; err != nil {
                    log.Printf("Warning: Failed to update ERPNextID: %v", err)
                }
            }

            return nil
        }); err != nil {
            return "", fmt.Errorf("error creating default company: %w", err)
        }

        // Get the ERPNext company ID again
        return s.GetERPNextCompanyIDForUser(db, userGTIPID)
    }

    return erpNextID, nil
}
```

## Migrasi Database

```go
// MigrateCreateCompanyTable creates the companies table and adds company_id column to users
func MigrateCreateCompanyTable(db *gorm.DB) error {
    log.Println("Running migration: create companies table and add company_id to users table")

    // Create companies table
    if err := db.Migrator().AutoMigrate(&models.Company{}); err != nil {
        log.Printf("Error creating companies table: %v", err)
        return err
    }
    log.Println("✅ companies table created or already exists")

    // Add company_id column to users if not exists
    if !db.Migrator().HasColumn(&models.User{}, "company_id") {
        if err := db.Migrator().AddColumn(&models.User{}, "CompanyID"); err != nil {
            log.Printf("Error adding company_id column to users: %v", err)
            return err
        }
        log.Println("✅ company_id column added to users table")
    } else {
        log.Println("company_id column already exists in users table, skipping")
    }

    return nil
}
```
