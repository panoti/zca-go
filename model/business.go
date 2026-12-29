package model

// BusinessCategory is what a business account works in.
type BusinessCategory int

const (
	BusinessOther                  BusinessCategory = 0
	BusinessRealEstate             BusinessCategory = 1
	BusinessTechnologyAndDevices   BusinessCategory = 2
	BusinessTravelAndHospitality   BusinessCategory = 3
	BusinessEducationAndTraining   BusinessCategory = 4
	BusinessShoppingAndRetail      BusinessCategory = 5
	BusinessCosmeticsAndBeauty     BusinessCategory = 6
	BusinessRestaurantAndCafe      BusinessCategory = 7
	BusinessAutoAndMotorbike       BusinessCategory = 8
	BusinessFashionAndApparel      BusinessCategory = 9
	BusinessFoodAndBeverage        BusinessCategory = 10
	BusinessMediaAndEntertainment  BusinessCategory = 11
	BusinessInternalCommunications BusinessCategory = 12
	BusinessTransportation         BusinessCategory = 13
	BusinessTelecommunications     BusinessCategory = 14
)

var businessNames = [...]string{
	"Dịch vụ khác (Không hiển thị)", "Bất động sản", "Công nghệ & Thiết bị", "Du lịch & Lưu trú", "Giáo dục & Đào tạo",
	"Mua sắm & Bán lẻ", "Mỹ phẩm & Làm đẹp", "Nhà hàng & Quán", "Ô tô & Xe máy", "Thời trang & May mặc", "Thực phẩm & Đồ uống",
	"Truyền thông & Giải trí", "Truyền thông nội bộ", "Vận tải", "Viễn thông",
}

// String returns the Vietnamese name that Zalo shows.
func (c BusinessCategory) String() string {
	if c < 0 || int(c) >= len(businessNames) {
		return ""
	}
	return businessNames[c]
}
