package tgbotapi

// PassportRequestInfoConfig 允许您请求护照信息
type PassportRequestInfoConfig struct {
	// BotID 字段说明待补充。
	BotID int `json:"bot_id"`
	// Scope JSON 序列化对象，描述命令相关的用户范围。默认为 BotCommandScopeDefault
	Scope *PassportScope `json:"scope"`
	// Nonce 字段说明待补充。
	Nonce string `json:"nonce"`
	// PublicKey 字段说明待补充。
	PublicKey string `json:"public_key"`
}

// PassportScopeElement 支持使用一个或多个元素之一。
type PassportScopeElement interface {
	ScopeType() string
}

// PassportScope 是请求的数据范围。
type PassportScope struct {
	// V 字段说明待补充。
	V int `json:"v"`
	// Data 可选。与回调按钮关联的数据。请注意，发起查询的消息不能包含带有此数据的回调按钮
	Data []PassportScopeElement `json:"data"`
}

// PassportScopeElementOneOfSeveral 允许您请求以下任意一项
// 要求的文件。
type PassportScopeElementOneOfSeveral struct {
}

// ScopeType 是范围类型。
func (eo *PassportScopeElementOneOfSeveral) ScopeType() string {
	return "one_of"
}

// PassportScopeElementOne 要求提供指定的元素。
type PassportScopeElementOne struct {
	Type string `json:"type"` // “personal_details”、“passport”、“driver_license”、“identity_card”、“internal_passport”、“address”、“utility_bill”、“bank_statement”、“rental_agreement”、“passport_registration”、“temporary_registration”、“phone_number”、“email” 之一
	// Selfie 可选。由用户提供的带有用户持有文档的自拍照的加密文件；如果需要“护照”、“驾驶执照”、“身份证”和“内部护照”，则可用。该文件可以使用随附的 EncryptedCredentials 进行解密和验证；对应 JSON 协议字面量依次为 `passport`、`driver_license`、`identity_card`、`internal_passport`
	Selfie bool `json:"selfie"`
	// Translation 可选。包含用户提供的文档翻译版本的加密文件数组；如果需要“护照”、“驾驶执照”、“身份卡”、“内部通行证”、“公用事业账单”、“银行结单”、“租赁协议”、“护照注册”和“临时注册”类型，则可用。可以使用随附的 EncryptedCredentials 来解密和验证文件；对应 JSON 协议字面量依次为 `passport`、`driver_license`、`identity_card`、`internal_passport`、`utility_bill`、`bank_statement`、`rental_agreement`、`passport_registration`、`temporary_registration`
	Translation bool `json:"translation"`
	// NativeNames 字段说明待补充。
	NativeNames bool `json:"native_name"`
}

// ScopeType 是范围类型。
func (eo *PassportScopeElementOne) ScopeType() string {
	return "one"
}

type (
	// PassportData 描述用户与机器人共享的 Telegram Passport 数据
	PassportData struct {
		// Data 包含与机器人共享的文档和其他 Telegram Passport 元素信息的数组
		Data []EncryptedPassportElement `json:"data"`

		// Credentials 解密数据所需的加密凭据
		Credentials *EncryptedCredentials `json:"credentials"`
	}

	// PassportFile 该对象代表上传到 Telegram Passport 的文件。目前，所有 Telegram Passport 文件解密后均为 JPEG
	// 格式，且不超过 10MB
	PassportFile struct {
		// FileID 该文件的标识符，可用于下载或重用该文件
		FileID string `json:"file_id"`

		// FileUniqueID 该文件的唯一标识符，对于不同的机器人来说，随着时间的推移应该是相同的。不能用于下载或重复使用该文件
		FileUniqueID string `json:"file_unique_id"`

		// FileSize 文件大小（以字节为单位）
		FileSize int `json:"file_size"`

		// FileDate 文件上传时的 Unix 时间
		FileDate int64 `json:"file_date"`
	}

	// EncryptedPassportElement 描述用户与机器人共享的文档或其他 Telegram Passport 元素
	EncryptedPassportElement struct {
		// Type 元素类型。 “个人详细信息”、“护照”、“驾驶执照”、“身份卡”、“内部护照”、“地址”、“公用事业账单”、“银行对账单”、“租赁协议”、“护照注册”、“临时注册”、“电话号码”、“电子邮件”之一；对应 JSON 协议字面量依次为 `personal_details`、`passport`、`driver_license`、`identity_card`、`internal_passport`、`address`、`utility_bill`、`bank_statement`、`rental_agreement`、`passport_registration`、`temporary_registration`、`phone_number`、`email`
		Type string `json:"type"`

		// Data 可选。用户提供的Base64编码的加密Telegram Passport元素数据；仅适用于“personal_details”、“passport”、
		// “driver_license”、“identity_card”、“internal_passport”和“address”类型。可以使用随附的
		// EncryptedCredentials 进行解密和验证
		Data string `json:"data,omitempty"`

		// PhoneNumber 可选。用户经过验证的电话号码；仅适用于“phone_number”类型
		PhoneNumber string `json:"phone_number,omitempty"`

		// Email 可选。用户经过验证的电子邮件地址；仅适用于“电子邮件”类型；对应 JSON 协议字面量依次为 `email`
		Email string `json:"email,omitempty"`

		// Files 可选。包含用户提供的文档的加密文件数组；仅适用于“utility_bill”、“bank_statement”、“rental_agreement”、
		// “passport_registration”和“temporary_registration”类型。可以使用随附的 EncryptedCredentials
		// 来解密和验证文件
		Files []PassportFile `json:"files,omitempty"`

		// FrontSide 可选。带有文档正面的加密文件，由用户提供；仅适用于“passport”、“driver_license”、
		// “identity_card”和“internal_passport”。该文件可以使用随附的 EncryptedCredentials 进行解密和验证
		FrontSide *PassportFile `json:"front_side,omitempty"`

		// ReverseSide 可选。文档反面的加密文件，由用户提供；仅适用于“driver_license”和“identity_card”。该文件可以使用随附的
		// EncryptedCredentials 进行解密和验证
		ReverseSide *PassportFile `json:"reverse_side,omitempty"`

		// Selfie 可选。由用户提供的带有用户持有文档的自拍照的加密文件；如果需要“护照”、“驾驶执照”、“身份证”和“内部护照”，则可用。该文件可以使用随附的 EncryptedCredentials 进行解密和验证；对应 JSON 协议字面量依次为 `passport`、`driver_license`、`identity_card`、`internal_passport`
		Selfie *PassportFile `json:"selfie,omitempty"`

		// Translation 可选。用户提供的文档翻译版本的加密文件数组；如果请求了“passport”、“driver_license”、“identity_card”、“internal_passport”、“utility_bill”、“bank_statement”、“rental_agreement”、“passport_registration”和“temporary_registration”类型的翻译，则可用
		Translation []PassportFile `json:"translation,omitempty"`

		// Hash 用于 PassportElementErrorUnspecified 的 Base64 编码元素哈希
		Hash string `json:"hash"`
	}

	// EncryptedCredentials 描述解密和验证 EncryptedPassportElement 所需的数据。有关数据解密和身份验证过程的完整说明，
	// 请参阅 Telegram Passport 文档
	EncryptedCredentials struct {
		// Data Base64 编码的加密 JSON 序列化数据，具有 EncryptedPassportElement 解密和身份验证所需的唯一用户有效负载、
		// 数据哈希值和秘密
		Data string `json:"data"`

		// Hash 用于数据身份验证的 Base64 编码的数据哈希
		Hash string `json:"hash"`

		// Secret Base64 编码的秘密，使用机器人的 RSA 公钥加密，数据解密所需
		Secret string `json:"secret"`
	}

	// PassportElementError 表示用户需要解决的已提交 Telegram Passport 元素错误
	PassportElementError interface{}

	// PassportElementErrorDataField 表示用户提供的数据字段之一存在问题。当字段的值更改时，错误被视为已解决
	PassportElementErrorDataField struct {
		// Source 错误来源，必须是 data
		Source string `json:"source"`

		// Type 用户 Telegram Passport 中存在错误的部分，“personal_details”、“passport”、“driver_license”、
		// “identity_card”、“internal_passport”、“address”之一
		Type string `json:"type"`

		// FieldName 有错误的数据字段名称
		FieldName string `json:"field_name"`

		// DataHash Base64 编码的数据哈希
		DataHash string `json:"data_hash"`

		// Message 错误信息
		Message string `json:"message"`
	}

	// PassportElementErrorFrontSide 表示文档正面存在问题。当文档正面的文件发生更改时，该错误被视为已解决
	PassportElementErrorFrontSide struct {
		// Source 错误来源，必须是 front_side
		Source string `json:"source"`

		// Type 用户 Telegram Passport 中存在问题的部分，“passport”、“driver_license”、“identity_card”、
		// “internal_passport”之一
		Type string `json:"type"`

		// FileHash 文件正面的 Base64 编码哈希值
		FileHash string `json:"file_hash"`

		// Message 错误信息
		Message string `json:"message"`
	}

	// PassportElementErrorReverseSide 代表文档反面的问题。当文档反面的文件发生更改时，该错误被视为已解决
	PassportElementErrorReverseSide struct {
		// Source 错误来源，必须是 reverse_side
		Source string `json:"source"`

		// Type 用户 Telegram Passport 中存在问题的部分，“driver_license”、“identity_card”之一
		Type string `json:"type"`

		// FileHash 文件的 Base64 编码哈希值以及文档的反面
		FileHash string `json:"file_hash"`

		// Message 错误信息
		Message string `json:"message"`
	}

	// PassportElementErrorSelfie 表示带有文档的自拍照存在问题。当包含自拍照的文件发生更改时，该错误被视为已解决
	PassportElementErrorSelfie struct {
		// Source 错误来源，必须是 selfie
		Source string `json:"source"`

		// Type 用户 Telegram Passport 中存在问题的部分，“passport”、“driver_license”、“identity_card”、
		// “internal_passport”之一
		Type string `json:"type"`

		// FileHash 包含自拍照的文件的 Base64 编码哈希
		FileHash string `json:"file_hash"`

		// Message 错误信息
		Message string `json:"message"`
	}

	// PassportElementErrorFile 表示文档扫描存在问题。当文档扫描的文件发生更改时，该错误被视为已解决
	PassportElementErrorFile struct {
		// Source 错误来源，必须是 file
		Source string `json:"source"`

		// Type 用户 Telegram Passport 中存在问题的部分，“utility_bill”、“bank_statement”、
		// “rental_agreement”、“passport_registration”、“temporary_registration”之一
		Type string `json:"type"`

		// FileHash Base64 编码的文件哈希
		FileHash string `json:"file_hash"`

		// Message 错误信息
		Message string `json:"message"`
	}

	// PassportElementErrorFiles 表示扫描列表存在问题。当包含扫描的文件列表发生更改时，该错误被视为已解决
	PassportElementErrorFiles struct {
		// Source 错误来源，必须是 files
		Source string `json:"source"`

		// Type 用户 Telegram Passport 中存在问题的部分，“utility_bill”、“bank_statement”、
		// “rental_agreement”、“passport_registration”、“temporary_registration”之一
		Type string `json:"type"`

		// FileHashes Base64 编码的文件哈希值列表
		FileHashes []string `json:"file_hashes"`

		// Message 错误信息
		Message string `json:"message"`
	}

	// Credentials 包含加密数据。
	Credentials struct {
		// Data 可选。与回调按钮关联的数据。请注意，发起查询的消息不能包含带有此数据的回调按钮
		Data SecureData `json:"secure_data"`
		// Nonce 与请求中给出的随机数相同
		Nonce string `json:"nonce"`
	}

	// SecureData 是字段及其加密值的映射。
	SecureData map[string]*SecureValue
	// 可包含以下字段：
	// PersonalDetails *SecureValue `json:"personal_details"`
	// Passport *SecureValue `json:"passport"`
	// InternalPassport *SecureValue `json:"internal_passport"`
	// DriverLicense *SecureValue `json:"driver_license"`
	// IdentityCard *SecureValue `json:"identity_card"`
	// Address *SecureValue `json:"address"`
	// UtilityBill *SecureValue `json:"utility_bill"`
	// BankStatement *SecureValue `json:"bank_statement"`
	// RentalAgreement *SecureValue `json:"rental_agreement"`
	// PassportRegistration *SecureValue `json:"passport_registration"`
	// TemporaryRegistration *SecureValue `json:"temporary_registration"`

	// SecureValue 包含 SecureData 项的加密值。
	SecureValue struct {
		// Data 可选。与回调按钮关联的数据。请注意，发起查询的消息不能包含带有此数据的回调按钮
		Data *DataCredentials `json:"data"`
		// FrontSide 可选。带有文档正面的加密文件，由用户提供；仅适用于“passport”、“driver_license”、“identity_card”和“internal_passport”。该文件可以使用随附的 EncryptedCredentials 进行解密和验证
		FrontSide *FileCredentials `json:"front_side"`
		// ReverseSide 可选。文档反面的加密文件，由用户提供；仅适用于“driver_license”和“identity_card”。该文件可以使用随附的 EncryptedCredentials 进行解密和验证
		ReverseSide *FileCredentials `json:"reverse_side"`
		// Selfie 可选。由用户提供的带有用户持有文档的自拍照的加密文件；如果需要“护照”、“驾驶执照”、“身份证”和“内部护照”，则可用。该文件可以使用随附的 EncryptedCredentials 进行解密和验证；对应 JSON 协议字面量依次为 `passport`、`driver_license`、`identity_card`、`internal_passport`
		Selfie *FileCredentials `json:"selfie"`
		// Translation 可选。包含用户提供的文档翻译版本的加密文件数组；如果需要“护照”、“驾驶执照”、“身份卡”、“内部通行证”、“公用事业账单”、“银行结单”、“租赁协议”、“护照注册”和“临时注册”类型，则可用。可以使用随附的 EncryptedCredentials 来解密和验证文件；对应 JSON 协议字面量依次为 `passport`、`driver_license`、`identity_card`、`internal_passport`、`utility_bill`、`bank_statement`、`rental_agreement`、`passport_registration`、`temporary_registration`
		Translation []*FileCredentials `json:"translation"`
		// Files 可选。包含用户提供的文档的加密文件数组；仅适用于“utility_bill”、“bank_statement”、“rental_agreement”、“passport_registration”和“temporary_registration”类型。可以使用随附的 EncryptedCredentials 来解密和验证文件
		Files []*FileCredentials `json:"files"`
	}

	// DataCredentials 包含解密数据所需的信息。
	DataCredentials struct {
		// DataHash 加密数据的校验和
		DataHash string `json:"data_hash"`
		// Secret 加密数据的密钥
		Secret string `json:"secret"`
	}

	// FileCredentials 包含解密文件所需的信息。
	FileCredentials struct {
		// FileHash 加密数据的校验和
		FileHash string `json:"file_hash"`
		// Secret 加密数据的密钥
		Secret string `json:"secret"`
	}

	// PersonalDetails 个人详细信息；参见 https://core.telegram.org/passport#personaldetails
	PersonalDetails struct {
		// FirstName 可选。私人聊天中对方的名字
		FirstName string `json:"first_name"`
		// LastName 可选。私人聊天中对方的姓氏
		LastName string `json:"last_name"`
		// MiddleName 字段说明待补充。
		MiddleName string `json:"middle_name"`
		// BirthDate 字段说明待补充。
		BirthDate string `json:"birth_date"`
		// Gender 字段说明待补充。
		Gender string `json:"gender"`
		// CountryCode 位置所在国家/地区的两个字母的 ISO 3166-1 alpha-2 国家/地区代码
		CountryCode string `json:"country_code"`
		// ResidenceCountryCode 字段说明待补充。
		ResidenceCountryCode string `json:"residence_country_code"`
		// FirstNameNative 字段说明待补充。
		FirstNameNative string `json:"first_name_native"`
		// LastNameNative 字段说明待补充。
		LastNameNative string `json:"last_name_native"`
		// MiddleNameNative 字段说明待补充。
		MiddleNameNative string `json:"middle_name_native"`
	}

	// IDDocumentData 参见 https://core.telegram.org/passport#iddocumentdata
	IDDocumentData struct {
		// DocumentNumber 字段说明待补充。
		DocumentNumber string `json:"document_no"`
		// ExpiryDate 字段说明待补充。
		ExpiryDate string `json:"expiry_date"`
	}
)
