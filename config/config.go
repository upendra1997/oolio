package config

type CouponFileConfig struct {
	GobFilePath string `json:"gob_file_path"`
	FilePath    string `json:"file_path"`
}

type CouponConfig struct {
	CouponFiles []CouponFileConfig `json:"coupon_files"`
}
