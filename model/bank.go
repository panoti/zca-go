package model

// BinBankCard is the number of a bank, as in VietQR.
type BinBankCard int

const (
	BankABBank                    BinBankCard = 970425 // NH TMCP An Bình
	BankACB                       BinBankCard = 970416 // NH TMCP Á Châu
	BankAgribank                  BinBankCard = 970405 // NH Nông nghiệp và Phát triển Nông thôn Việt Nam
	BankBIDV                      BinBankCard = 970418 // NH TMCP Đầu tư và Phát triển Việt Nam
	BankBNPParibasHCM             BinBankCard = 963666 // Ngân hàng BNP Paribas - CN TP. Hồ Chí Minh
	BankBNPParibasHN              BinBankCard = 963668 // Ngân hàng BNP Paribas - CN Hà Nội
	BankBVBank                    BinBankCard = 970454 // NH TMCP Bản Việt
	BankBacABank                  BinBankCard = 970409 // NH TMCP Bắc Á
	BankBaoVietBank               BinBankCard = 970438 // NH TMCP Bảo Việt
	BankCAKE                      BinBankCard = 546034 // NH số CAKE by VPBank - TMCP Việt Nam Thịnh Vượng
	BankCathayUnitedHCM           BinBankCard = 168999 // Ngân hàng Cathay United - CN TP. Hồ Chí Minh
	BankVCBNeo                    BinBankCard = 970444 // NH Thương mại TNHH MTV Xây dựng Việt Nam
	BankCIMBBank                  BinBankCard = 422589 // NH TNHH MTV CIMB Việt Nam
	BankCoopBank                  BinBankCard = 970446 // NH Hợp tác xã Việt Nam
	BankDBSBank                   BinBankCard = 796500 // NH TNHH MTV Phát triển Singapore - CN TP. Hồ Chí Minh
	BankDongABank                 BinBankCard = 970406 // NH TMCP Đông Á
	BankEximbank                  BinBankCard = 970431 // NH TMCP Xuất Nhập khẩu Việt Nam
	BankCitibank                  BinBankCard = 533948 // Ngân hàng Citibank Việt Nam
	BankGPBank                    BinBankCard = 970408 // NH TMCP Dầu khí Toàn cầu
	BankHDBank                    BinBankCard = 970437 // NH TMCP Phát triển TP. Hồ Chí Minh
	BankHSBC                      BinBankCard = 458761 // NH TNHH MTV HSBC (Việt Nam)
	BankHongLeongBank             BinBankCard = 970442 // NH TNHH MTV Hong Leong Việt Nam
	BankIBKHCM                    BinBankCard = 970456 // NH Công nghiệp Hàn Quốc - CN TP. Hồ Chí Minh
	BankIBKHN                     BinBankCard = 970455 // NH Công nghiệp Hàn Quốc - CN Hà Nội
	BankIndovinaBank              BinBankCard = 970434 // NH TNHH Indovina
	BankKBank                     BinBankCard = 668888 // NH Đại chúng TNHH Kasikornbank - CN TP. Hồ Chí Minh
	BankKienlongBank              BinBankCard = 970452 // NH TMCP Kiên Long
	BankKookminBankHCM            BinBankCard = 970463 // NH Kookmin - CN TP. Hồ Chí Minh
	BankKookminBankHN             BinBankCard = 970462 // NH Kookmin - CN Hà Nội
	BankLiobank                   BinBankCard = 963369 // Liobank by OCB
	BankLPBank                    BinBankCard = 970449 // NH TMCP Lộc Phát Việt Nam
	BankMBBank                    BinBankCard = 970422 // NH TMCP Quân đội
	BankMSB                       BinBankCard = 970426 // NH TMCP Hàng Hải
	BankMoMo                      BinBankCard = 971025 // MoMo
	BankNCB                       BinBankCard = 970419 // NH TMCP Quốc Dân
	BankNamABank                  BinBankCard = 970428 // NH TMCP Nam Á
	BankNongHyupBank              BinBankCard = 801011 // NH Nonghyup - CN Hà Nội
	BankOCB                       BinBankCard = 970448 // NH TMCP Phương Đông
	BankOceanBank                 BinBankCard = 970414 // NH Thương mại TNHH MTV Đại Dương
	BankPGBank                    BinBankCard = 970430 // NH TMCP Thịnh vượng và Phát triển
	BankPVcomBank                 BinBankCard = 970412 // NH TMCP Đại Chúng Việt Nam
	BankPublicBankVietnam         BinBankCard = 970439 // NH TNHH MTV Public Việt Nam
	BankSCB                       BinBankCard = 970429 // NH TMCP Sài Gòn
	BankSHB                       BinBankCard = 970443 // NH TMCP Sài Gòn - Hà Nội
	BankSacombank                 BinBankCard = 970403 // NH TMCP Sài Gòn Thương Tín
	BankSaigonBank                BinBankCard = 970400 // NH TMCP Sài Gòn Công Thương
	BankSeABank                   BinBankCard = 970440 // NH TMCP Đông Nam Á
	BankShinhanBank               BinBankCard = 970424 // NH TNHH MTV Shinhan Việt Nam
	BankStandardCharteredVietnam  BinBankCard = 970410 // NH TNHH MTV Standard Chartered Bank Việt Nam
	BankTNEX                      BinBankCard = 963326 // NH số TNEX
	BankTPBank                    BinBankCard = 970423 // NH TMCP Tiên Phong
	BankTechcombank               BinBankCard = 970407 // NH TMCP Kỹ thương Việt Nam
	BankTimo                      BinBankCard = 963388 // NH số Timo by Bản Việt Bank
	BankUBank                     BinBankCard = 546035 // NH số UBank by VPBank
	BankUnitedOverseasBankVietnam BinBankCard = 970458 // NH United Overseas Bank Việt Nam
	BankVIB                       BinBankCard = 970441 // NH TMCP Quốc tế Việt Nam
	BankVPBank                    BinBankCard = 970432 // NH TMCP Việt Nam Thịnh Vượng
	BankVRB                       BinBankCard = 970421 // NH Liên doanh Việt - Nga
	BankVietABank                 BinBankCard = 970427 // NH TMCP Việt Á
	BankVietBank                  BinBankCard = 970433 // NH TMCP Việt Nam Thương Tín
	BankVietcombank               BinBankCard = 970436 // NH TMCP Ngoại Thương Việt Nam
	BankVietinBank                BinBankCard = 970415 // NH TMCP Công thương Việt Nam
	BankWooriBank                 BinBankCard = 970457 // NH TNHH MTV Woori Việt Nam
)

// BankInfo is a bank that Zalo knows.
type BankInfo struct {
	Bin           Int    `json:"bin"` // a BinBankCard
	Logo          string `json:"logo"`
	Name          string `json:"name"`
	NameEng       string `json:"name_eng"`
	ShortName     string `json:"short_name"`
	SearchKeyWord string `json:"search_key_word"`
}

// BankAccount is one of our bank accounts, saved to be sent as a card. BankLogo and BankName are not in every answer.
type BankAccount struct {
	ID         ID        `json:"id"`
	Bin        Int       `json:"bin"` // a BinBankCard
	Default    Int       `json:"default"`
	BankNumber ID        `json:"bank_number"`
	BankLogo   string    `json:"bank_logo"`
	HolderName string    `json:"holder_name"`
	CreatedAt  Timestamp `json:"created_at"`
	UpdatedAt  Timestamp `json:"updated_at"`
	AccountID  Int       `json:"account_id"`
	BankName   string    `json:"bank_name"`
	IsDefault  Int       `json:"is_default"`
}
