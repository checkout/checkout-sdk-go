package payments

import (
	"time"

	"github.com/checkout/checkout-sdk-go/v3/common"
)

const PathPayments = "payments"

// ProcessingCardType is the credit or debit selection for a combo card, as declared on
// processing.card_type.
//
// Distinct from common.CardType, which carries the upper-case card-metadata values returned on a
// card source (CREDIT, DEBIT, PREPAID and so on). This enum is the lower-case request value.
type ProcessingCardType string

const (
	ProcessingCardTypeCredit ProcessingCardType = "credit"
	ProcessingCardTypeDebit  ProcessingCardType = "debit"
)

type PaymentType string

const (
	Regular     PaymentType = "Regular"
	Recurring   PaymentType = "Recurring"
	MOTO        PaymentType = "MOTO"
	Installment PaymentType = "Installment"
	PayLaterPT  PaymentType = "PayLater"
	Unscheduled PaymentType = "Unscheduled"
)

type PaymentStatus string

const (
	Active            PaymentStatus = "Active"
	Pending           PaymentStatus = "Pending"
	Authorized        PaymentStatus = "Authorized"
	CardVerified      PaymentStatus = "Card Verified"
	Voided            PaymentStatus = "Voided"
	PartiallyCaptured PaymentStatus = "Partially Captured"
	Captured          PaymentStatus = "Captured"
	PartiallyRefunded PaymentStatus = "Partially Refunded"
	Refunded          PaymentStatus = "Refunded"
	Declined          PaymentStatus = "Declined"
	Canceled          PaymentStatus = "Canceled"
	Expired           PaymentStatus = "Expired"
	Requested         PaymentStatus = "Requested"
	Paid              PaymentStatus = "Paid"
)

type Exemption string

const (
	None                      Exemption = "none"
	LowValue                  Exemption = "low_value"
	RecurringOperation        Exemption = "recurring_operation"
	TransactionRiskAssessment Exemption = "transaction_risk_assessment"
	SecureCorporatePayment    Exemption = "secure_corporate_payment"
	TrustedListing            Exemption = "trusted_listing"
	ThreeDsOutage             Exemption = "3ds_outage"
	ScaDelegation             Exemption = "sca_delegation"
	OutOfScaScope             Exemption = "out_of_sca_scope"
	Other                     Exemption = "other"
	LowRiskProgram            Exemption = "low_risk_program"
)

type ThreeDsEnrollmentStatus string

const (
	Yes ThreeDsEnrollmentStatus = "Y"
	No  ThreeDsEnrollmentStatus = "N"
	U   ThreeDsEnrollmentStatus = "U"
)

type ActionType string

const (
	AuthorizationYes ActionType = "Authorization"
	CardVerification ActionType = "Card Verification"
	Void             ActionType = "Void"
	Capture          ActionType = "Capture"
	Refund           ActionType = "Refund"
	Payout           ActionType = "Payout"
	Return           ActionType = "Return"
)

type NetworkTokenType string

const (
	Vts       NetworkTokenType = "vts"
	Mdes      NetworkTokenType = "mdes"
	ApplePay  NetworkTokenType = "applepay"
	GooglePay NetworkTokenType = "googlepay"
)

type PreferredSchema string

const (
	Visa            PreferredSchema = "visa"
	Mastercard      PreferredSchema = "mastercard"
	CartesBancaires PreferredSchema = "cartes_bancaires"
)

type ProductType string

const (
	QrCode           ProductType = "QR Code"
	InApp            ProductType = "In-App"
	OfficialAccount  ProductType = "Official Account"
	MiniProgram      ProductType = "Mini Program"
	PayInFull        ProductType = "pay_in_full"
	PayByInstalment  ProductType = "pay_by_instalment"
	PayByInstalment2 ProductType = "pay_by_instalment2"
	PayByInstalment3 ProductType = "pay_by_instalment3"
	PayByInstalment4 ProductType = "pay_by_instalment4"
	PayByInstalment6 ProductType = "pay_by_instalment6"
	Invoice          ProductType = "invoice"
	PayLater         ProductType = "pay_later"
)

type MerchantInitiatedReason string

const (
	DelayedCharge   MerchantInitiatedReason = "Delayed_charge"
	Resubmission    MerchantInitiatedReason = "Resubmission"
	NoShow          MerchantInitiatedReason = "No_show"
	Reauthorization MerchantInitiatedReason = "Reauthorization"
)

type TerminalType string

const (
	App TerminalType = "APP"
	Wap TerminalType = "WAP"
	Web TerminalType = "WEB"
)

type OsType string

const (
	Android OsType = "ANDROID"
	Ios     OsType = "IOS"
)

type ShippingPreference string

const (
	NoShipping         ShippingPreference = "NO_SHIPPING"
	SetProvidedAddress ShippingPreference = "SET_PROVIDED_ADDRESS"
	GetFromFile        ShippingPreference = "GET_FROM_FILE"
)

type UserAction string

const (
	PayNow   UserAction = "PAY_NOW"
	Continue UserAction = "CONTINUE"
)

type FundTransferType string

const (
	AA  FundTransferType = "AA"
	PP  FundTransferType = "PP"
	FT  FundTransferType = "FT"
	FD  FundTransferType = "FD"
	PD  FundTransferType = "PD"
	LO  FundTransferType = "LO"
	OG  FundTransferType = "OG"
	CO4 FundTransferType = "CO4"
	CO7 FundTransferType = "CO7"
	C52 FundTransferType = "C52"
	C55 FundTransferType = "C55"
)

type PaymentContextsShippingMethod string

const (
	Digital        PaymentContextsShippingMethod = "Digital"
	PickUp         PaymentContextsShippingMethod = "PickUp"
	BillingAddress PaymentContextsShippingMethod = "BillingAddress"
	OtherAddress   PaymentContextsShippingMethod = "OtherAddress"
)

type PanProcessedType string

const (
	FPAN PanProcessedType = "fpan"
	DPAN PanProcessedType = "dpan"
)

type StorePaymentDetailsType string

const (
	Disabled       StorePaymentDetailsType = "disabled"
	Enabled        StorePaymentDetailsType = "enabled"
	CollectConsent StorePaymentDetailsType = "collect_consent"
)

type PaymentPurposeType string

const (
	DonationsPPT         PaymentPurposeType = "donations"
	EducationPPT         PaymentPurposeType = "education"
	EmergencyNeedPPT     PaymentPurposeType = "emergency_need"
	ExpatriationPPT      PaymentPurposeType = "expatriation"
	FamilySupportPPT     PaymentPurposeType = "family_support"
	FinancialServicesPPT PaymentPurposeType = "financial_services"
	GiftsPPT             PaymentPurposeType = "gifts"
	IncomePPT            PaymentPurposeType = "income"
	InsurancePPT         PaymentPurposeType = "insurance"
	InvestmentPPT        PaymentPurposeType = "investment"
	ItServicesPPT        PaymentPurposeType = "it_services"
	LeisurePPT           PaymentPurposeType = "leisure"
	LoanPaymentPPT       PaymentPurposeType = "loan_payment"
	MedicalTreatmentPPT  PaymentPurposeType = "medical_treatment"
	OtherPPT             PaymentPurposeType = "other"
	PensionPPT           PaymentPurposeType = "pension"
	RoyaltiesPPT         PaymentPurposeType = "royalties"
	SavingsPPT           PaymentPurposeType = "savings"
	TravelAndTourismPPT  PaymentPurposeType = "travel_and_tourism"
)

type LocalType string

const (
	ArLT    LocalType = "ar"
	DaDKLT  LocalType = "da-DK"
	DeDELT  LocalType = "de-DE"
	ElELLT  LocalType = "el"
	EnGBLT  LocalType = "en-GB"
	EsESLT  LocalType = "es-ES"
	FiFILT  LocalType = "fi-FI"
	FilPhLT LocalType = "fil-PH"
	FrFRLT  LocalType = "fr-FR"
	HiInLT  LocalType = "hi-IN"
	IdIDLT  LocalType = "id-ID"
	ItITLT  LocalType = "it-IT"
	JaJpLT  LocalType = "ja-JP"
	KoKRLT  LocalType = "ko-KR"
	MsMYLT  LocalType = "ms-MY"
	NbNOLT  LocalType = "nb-NO"
	NlNLLT  LocalType = "nl-NL"
	PtPTLT  LocalType = "pt-PT"
	SvSELT  LocalType = "sv-SE"
	ThTHLT  LocalType = "th-TH"
	ViVNLT  LocalType = "vi-VN"
	ZhCNLT  LocalType = "zh-CN"
	ZhHkLT  LocalType = "zh-HK"
	ZhTWLT  LocalType = "zh-TW"
)

type AmountVariabilityType string

const (
	FixedAVT    AmountVariabilityType = "Fixed"
	VariableAVT AmountVariabilityType = "Variable"
)

type CharacterSetType string

const (
	KANJICST    CharacterSetType = "kanji"
	KATAKANACST CharacterSetType = "katakana"
)

type ThreeDsReqAuthMethodType string

const (
	ThreeDsFederatedId                              ThreeDsReqAuthMethodType = "federated_id"
	ThreeDsFidoAuthenticator                        ThreeDsReqAuthMethodType = "fido_authenticator"
	ThreeDsFidoAuthenticatorFidoAssuranceDataSigned ThreeDsReqAuthMethodType = "fido_authenticator_fido_assurance_data_signed"
	ThreeDsIssuerCredentials                        ThreeDsReqAuthMethodType = "issuer_credentials"
	ThreeDsNoAuthenticationOccurred                 ThreeDsReqAuthMethodType = "no_threeds_requestor_authentication_occurred"
	ThreeDsSrcAssuranceData                         ThreeDsReqAuthMethodType = "src_assurance_data"
	ThreeDsOwnCredentials                           ThreeDsReqAuthMethodType = "three3ds_requestor_own_credentials"
	ThreeDsThirdPartyAuthentication                 ThreeDsReqAuthMethodType = "third_party_authentication"
)

type AuthenticationMethodType string

const (
	FederatedId              AuthenticationMethodType = "federated_id"
	Fido                     AuthenticationMethodType = "fido"
	IssuerCredentials        AuthenticationMethodType = "issuer_credentials"
	NoAuthentication         AuthenticationMethodType = "no_authentication"
	OwnCredentials           AuthenticationMethodType = "own_credentials"
	ThirdPartyAuthentication AuthenticationMethodType = "third_party_authentication"
)

type AccountTypeCardProductType string

const (
	Credit        AccountTypeCardProductType = "credit"
	Debit         AccountTypeCardProductType = "debit"
	NotApplicable AccountTypeCardProductType = "not_applicable"
)

type ServiceType string

const (
	SameDayST  ServiceType = "same_day"
	StandardST ServiceType = "standard"
)

type AccountUpdateStatusType string

const (
	CardUpdatedAUST       AccountUpdateStatusType = "card_updated"
	CardExpiryUpdatedAUST AccountUpdateStatusType = "card_expiry_updated"
	CardClosedAUST        AccountUpdateStatusType = "card_closed"
	ContactHolderAUST     AccountUpdateStatusType = "contact_holder"
)

type DeliveryTimeframe string

const (
	ElectronicDelivery DeliveryTimeframe = "electronic_delivery"
	SameDay            DeliveryTimeframe = "same_day"
	Overnight          DeliveryTimeframe = "overnight"
	TwoDayOrMore       DeliveryTimeframe = "two_day_or_more"
)

type ItemType string

const (
	DigitalIT  ItemType = "digital"
	DiscountIT ItemType = "discount"
	PhysicalIT ItemType = "physical"
)

type ItemSubType string

const (
	Blockchain     ItemSubType = "blockchain"
	CBDC           ItemSubType = "cbdc"
	Cryptocurrency ItemSubType = "cryptocurrency"
	NFT            ItemSubType = "nft"
	Stablecoin     ItemSubType = "stablecoin"
)

type (
	// AirlineData contains information about the airline ticket and flights booked by the
	// customer.
	//
	// Passenger accepts both wire shapes; see AirlineData.UnmarshalJSON.
	AirlineData struct {
		// Ticket contains information about the airline ticket.
		// [Optional]
		Ticket *Ticket `json:"ticket,omitempty"`

		// Passenger contains information about the passenger(s) on the flight.
		// [Optional]
		//
		// The API returns this as an array. Some payment methods, PayPal among them, send a
		// single object instead, which the specification allows on the payment sessions,
		// hosted payments and payment links interfaces. Both shapes are accepted on
		// deserialization and normalized to a slice; marshaling always emits an array.
		Passenger []Passenger `json:"passenger,omitempty"`

		// FlightLegDetails contains information about the flight leg(s) booked by the customer.
		// [Optional]
		FlightLegDetails []FlightLegDetails `json:"flight_leg_details,omitempty"`
	}

	// Ticket contains information about the airline ticket.
	Ticket struct {
		// Number is the ticket's unique identifier.
		// [Optional]
		Number string `json:"number,omitempty"`

		// IssueDate is the date the airline ticket was issued.
		// [Optional]
		// Format: yyyy-MM-dd
		IssueDate *common.APIShortDate `json:"issue_date,omitempty"`

		// IssuingCarrierCode is the carrier code of the ticket issuer.
		// [Optional]
		IssuingCarrierCode string `json:"issuing_carrier_code,omitempty"`

		// TravelPackageIndicator is C = Car rental reservation, A = Airline flight reservation,
		// B = Both car rental and airline flight reservations included, N = Unknown.
		// [Optional]
		TravelPackageIndicator string `json:"travel_package_indicator,omitempty"`

		// TravelAgencyName is the name of the travel agency.
		// [Optional]
		TravelAgencyName string `json:"travel_agency_name,omitempty"`

		// TravelAgencyCode is the unique identifier from IATA or ARC for the travel agency that
		// issues the ticket.
		// [Optional]
		TravelAgencyCode string `json:"travel_agency_code,omitempty"`
	}

	// Passenger contains information about a passenger on the flight.
	Passenger struct {
		// FirstName is the passenger's first name.
		// [Optional]
		FirstName string `json:"first_name,omitempty"`

		// LastName is the passenger's last name.
		// [Optional]
		LastName string `json:"last_name,omitempty"`

		// DateOfBirth is the passenger's date of birth.
		// [Optional]
		// Format: yyyy-MM-dd
		DateOfBirth *common.APIShortDate `json:"date_of_birth,omitempty"`

		// Address contains information about the passenger's address.
		// [Optional]
		//
		// The specification defines exactly one property on this object, country. This was
		// previously the wider common.Address, whose other members the API does not read here.
		Address *PassengerAddress `json:"address,omitempty"`
	}

	// PassengerAddress contains information about a passenger's address.
	PassengerAddress struct {
		// Country is the two-letter ISO country code of the passenger's country of residence.
		// [Optional]
		Country common.Country `json:"country,omitempty"`
	}

	// FlightLegDetails contains information about a flight leg booked by the customer.
	FlightLegDetails struct {
		// FlightNumber is the flight identifier.
		// [Optional]
		FlightNumber string `json:"flight_number,omitempty"`

		// CarrierCode is the IATA 2-letter accounting code (PAX) that identifies the carrier.
		// This field is required if the airline data includes leg details.
		// [Optional]
		CarrierCode string `json:"carrier_code,omitempty"`

		// ClassOfTravelling is a one-letter travel class identifier. The following are common:
		// F = First class, J = Business class, Y = Economy class, W = Premium economy.
		// [Optional]
		ClassOfTravelling string `json:"class_of_travelling,omitempty"`

		// DepartureAirport is the IATA three-letter airport code of the departure airport.
		// This field is required if the airline data includes leg details.
		// [Optional]
		DepartureAirport string `json:"departure_airport,omitempty"`

		// DepartureDate is the date of the scheduled take off.
		// [Optional]
		// Format: yyyy-MM-dd
		DepartureDate *common.APIShortDate `json:"departure_date,omitempty"`

		// DepartureTime is the time of the scheduled take off.
		// [Optional]
		DepartureTime string `json:"departure_time,omitempty"`

		// ArrivalAirport is the IATA 3-letter airport code of the destination airport.
		// This field is required if the airline data includes leg details.
		// [Optional]
		ArrivalAirport string `json:"arrival_airport,omitempty"`

		// StopOverCode is a one-letter code that indicates whether the passenger is entitled to
		// make a stopover. Can be a space, O if the passenger is entitled to make a stopover, or
		// X if they are not.
		// [Optional]
		StopOverCode string `json:"stop_over_code,omitempty"`

		// FareBasisCode is the fare basis code, alphanumeric.
		// [Optional]
		FareBasisCode string `json:"fare_basis_code,omitempty"`
	}

	ShippingInfo struct {
		ShippingCompany       string `json:"shipping_company,omitempty"`
		ShippingMethod        string `json:"shipping_method,omitempty"`
		TrackingNumber        string `json:"tracking_number,omitempty"`
		TrackingUri           string `json:"tracking_uri,omitempty"`
		ReturnShippingCompany string `json:"return_shipping_company,omitempty"`
		ReturnTrackingNumber  string `json:"return_tracking_number,omitempty"`
		ReturnTrackingUri     string `json:"return_tracking_uri,omitempty"`
	}

	ShippingDetailsFlowHostedLinks struct {
		Address *common.Address `json:"address,omitempty"`
		Phone   *common.Phone   `json:"phone,omitempty"`
	}

	ShippingDetails struct {
		FirstName      string                        `json:"first_name,omitempty"`
		LastName       string                        `json:"last_name,omitempty"`
		Email          string                        `json:"email,omitempty"`
		Address        *common.Address               `json:"address,omitempty"`
		Phone          *common.Phone                 `json:"phone,omitempty"`
		FromAddressZip string                        `json:"from_address_zip,omitempty"`
		Timeframe      DeliveryTimeframe             `json:"time_frame,omitempty"`
		Method         PaymentContextsShippingMethod `json:"method,omitempty"`
		Delay          int                           `json:"delay"`
	}

	PaymentSegment struct {
		Brand            string `json:"brand,omitempty"`
		BusinessCategory string `json:"business_category,omitempty"`
		Market           string `json:"market,omitempty"`
	}

	// Dunning is the configuration of asynchronous Dunning retries (DunningRetryRequest).
	Dunning struct {
		// Enabled indicates if Checkout.com retries the payment when it's declined with a supported decline code.
		// [Required]
		Enabled bool `json:"enabled"`
		// MaxAttempts is the maximum number of authorization retry attempts, excluding the initial authorization.
		// [Optional]
		// min 1
		// max 15
		// Default: 6
		MaxAttempts int `json:"max_attempts,omitempty" default:"6"`
		// EndAfterDays is the maximum number of days between the initial request and the final retry attempt.
		// [Optional]
		// min 1
		// max 60
		// Default: 30
		EndAfterDays int `json:"end_after_days,omitempty" default:"30"`
	}

	// Downtime is the configuration of asynchronous Downtime retries (DowntimeRetryRequest).
	Downtime struct {
		// Enabled indicates if Checkout.com retries the payment when it's declined due to issuer or acquirer downtime.
		// [Required]
		Enabled bool `json:"enabled"`
	}

	// PaymentRetryRequest is the configuration of asynchronous retries for a payment request (RetryRequest).
	PaymentRetryRequest struct {
		// Dunning is the configuration of asynchronous Dunning retries.
		// [Optional]
		Dunning *Dunning `json:"dunning,omitempty"`
		// Downtime is the configuration of asynchronous Downtime retries.
		// [Optional]
		Downtime *Downtime `json:"downtime,omitempty"`

		// Enabled indicates whether asynchronous retries are enabled for the payment.
		// [Required]
		Enabled bool `json:"enabled"`
		// MaxAttempts is not part of the retry request schema and is not read by the API at this level.
		// [Optional]
		//
		// Deprecated: for customer_retry use CustomerRetry.MaxAttempts; for retry use Dunning.MaxAttempts.
		// This field will be removed in the next major version.
		MaxAttempts int `json:"max_attempts,omitempty"`
		// EndAfterDays is not part of the retry request schema and is not read by the API at this level.
		// [Optional]
		//
		// Deprecated: for retry use Dunning.EndAfterDays (customer_retry has no equivalent).
		// This field will be removed in the next major version.
		EndAfterDays int `json:"end_after_days,omitempty"`
	}

	// CustomerRetry configures the parameters for customer retries, which are payment attempts performed by
	// the customer on the checkout page (customer_retry on hosted payments, payment links and payment sessions).
	CustomerRetry struct {
		// MaxAttempts is the maximum number of customer retry attempts, excluding the initial payment attempt.
		// A pointer so that an explicit 0 is sent.
		// [Optional]
		// min 0
		// max 5
		// Default: 5
		MaxAttempts *int `json:"max_attempts,omitempty"`
	}

	LocalDescriptor struct {
		Name         string           `json:"name,omitempty"`
		CharacterSet CharacterSetType `json:"character_set,omitempty"`
	}

	BillingDescriptor struct {
		Name            string            `json:"name,omitempty"`
		City            string            `json:"city,omitempty"`
		Reference       string            `json:"reference,omitempty"`
		LocalDescriptor []LocalDescriptor `json:"local_descriptor,omitempty"`
	}

	MerchantAuthenticationInfo struct {
		ThreeDsReqAuthMethod    ThreeDsReqAuthMethodType `json:"three_ds_req_auth_method,omitempty"`
		ThreeDSReqAuthTimestamp *time.Time               `json:"three_ds_req_auth_timestamp,omitempty"`
		ThreeDsReqAuthData      string                   `json:"three_ds_req_auth_data,omitempty"`
	}

	AccountInfo struct {
		PurchaseCount                  int64                                     `json:"purchase_count,omitempty"`
		AccountAge                     string                                    `json:"account_age,omitempty"`
		AddCardAttempts                int64                                     `json:"add_card_attempts,omitempty"`
		ShippingAddressAge             string                                    `json:"shipping_address_age,omitempty"`
		AccountNameMatchesShippingName bool                                      `json:"account_name_matches_shipping_name,omitempty"`
		SuspiciousAccountActivity      bool                                      `json:"suspicious_account_activity,omitempty"`
		TransactionsToday              int64                                     `json:"transactions_today,omitempty"`
		AuthenticationMethod           AuthenticationMethodType                  `json:"authentication_method,omitempty"` // Deprecated field
		CardholderAccountAgeIndicator  common.CardholderAccountAgeIndicatorType  `json:"cardholder_account_age_indicator,omitempty"`
		AccountChange                  *time.Time                                `json:"account_change,omitempty"`
		AccountChangeIndicator         common.AccountChangeIndicatorType         `json:"account_change_indicator,omitempty"`
		AccountDate                    *time.Time                                `json:"account_date,omitempty"`
		AccountPasswordChange          string                                    `json:"account_password_change,omitempty"`
		AccountPasswordChangeIndicator common.AccountPasswordChangeIndicatorType `json:"account_password_change_indicator,omitempty"`
		TransactionsPerYear            int                                       `json:"transactions_per_year,omitempty"`
		PaymentAccountAge              *time.Time                                `json:"payment_account_age,omitempty"`
		ShippingAddressUsage           *time.Time                                `json:"shipping_address_usage,omitempty"`
		AccountType                    AccountTypeCardProductType                `json:"account_type,omitempty"`
		AccountId                      string                                    `json:"account_id,omitempty"`
	}

	ThreeDsRequestFlowHostedLinks struct {
		Enabled            bool                      `json:"enabled"`
		AttemptN3D         bool                      `json:"attempt_n3d"`
		ChallengeIndicator common.ChallengeIndicator `json:"challenge_indicator,omitempty" default:"NoPreference"`
		Exemption          Exemption                 `json:"exemption,omitempty"`
		AllowUpgrade       bool                      `json:"allow_upgrade,omitempty"`
	}

	ThreeDsRequest struct {
		Enabled                    bool                        `json:"enabled"`
		AttemptN3D                 bool                        `json:"attempt_n3d"`
		Eci                        string                      `json:"eci,omitempty"`
		Cryptogram                 string                      `json:"cryptogram,omitempty"`
		Xid                        string                      `json:"xid,omitempty"`
		Version                    string                      `json:"version,omitempty"`
		Exemption                  Exemption                   `json:"exemption,omitempty"`
		ChallengeIndicator         common.ChallengeIndicator   `json:"challenge_indicator,omitempty" default:"NoPreference"`
		AllowUpgrade               bool                        `json:"allow_upgrade,omitempty"`
		Status                     string                      `json:"status,omitempty"`
		AuthenticationDate         *time.Time                  `json:"authentication_date,omitempty"`
		AuthenticationAmount       float64                     `json:"authentication_amount"`
		FlowType                   common.ThreeDsFlowType      `json:"flow_type,omitempty"`
		StatusReasonCode           string                      `json:"status_reason_code,omitempty"`
		ChallengeCancelReason      string                      `json:"challenge_cancel_reason,omitempty"`
		Score                      string                      `json:"score,omitempty"`
		CryptogramAlgorithm        string                      `json:"cryptogram_algorithm,omitempty"`
		AuthenticationId           string                      `json:"authentication_id,omitempty"`
		MerchantAuthenticationInfo *MerchantAuthenticationInfo `json:"merchant_authentication_info,omitempty"`
		AccountInfo                *AccountInfo                `json:"account_info,omitempty"`
	}

	Network struct {
		Ipv4  string `json:"ipv4,omitempty"`
		Ipv6  string `json:"ipv6,omitempty"`
		Tor   bool   `json:"tor,omitempty"`
		Vpn   bool   `json:"vpn,omitempty"`
		Proxy bool   `json:"proxy,omitempty"`
	}

	Provider struct {
		Id   string `json:"id,omitempty"`
		Name string `json:"name,omitempty"`
	}

	DeviceDetails struct {
		UserAgent         string    `json:"user_agent,omitempty"`
		Network           *Network  `json:"network,omitempty"`
		Provider          *Provider `json:"provider,omitempty"`
		Timestamp         string    `json:"timestamp,omitempty"`
		Timezone          string    `json:"timezone,omitempty"`
		VirtualMachine    bool      `json:"virtual_machine,omitempty"`
		Incognito         bool      `json:"incognito,omitempty"`
		Jailbroken        bool      `json:"jailbroken,omitempty"`
		Rooted            bool      `json:"rooted,omitempty"`
		JavaEnabled       *bool     `json:"java_enabled,omitempty"`
		JavascriptEnabled *bool     `json:"javascript_enabled,omitempty"`
		Language          string    `json:"language,omitempty"`
		ColorDepth        string    `json:"color_depth,omitempty"`
		ScreenHeight      string    `json:"screen_height,omitempty"`
		ScreenWidth       string    `json:"screen_width,omitempty"`
	}

	RiskRequest struct {
		Enabled         bool           `json:"enabled" default:"true"`
		DeviceSessionId string         `json:"device_session_id,omitempty"`
		Device          *DeviceDetails `json:"device,omitempty"`
	}

	PaymentRecipient struct {
		DateOfBirth   string          `json:"dob,omitempty"`
		AccountNumber string          `json:"account_number,omitempty"`
		Address       *common.Address `json:"address,omitempty"`
		CountryCode   common.Country  `json:"country_code,omitempty"`
		Zip           string          `json:"zip,omitempty"`
		FirstName     string          `json:"first_name,omitempty"`
		LastName      string          `json:"last_name,omitempty"`
	}

	// Guest contains information about a guest staying at the accommodation.
	Guest struct {
		// FirstName is the first name of the guest.
		// [Optional]
		FirstName string `json:"first_name,omitempty"`

		// LastName is the last name of the guest.
		// [Optional]
		LastName string `json:"last_name,omitempty"`

		// DateOfBirth is the date of birth of the guest.
		// [Optional]
		// Format: yyyy-MM-dd
		DateOfBirth *common.APIShortDate `json:"date_of_birth,omitempty"`
	}

	// Room contains information about a room booked by the customer.
	Room struct {
		// Rate is, for lodging, the nightly rate for one room. For cruise, it is the total cost
		// of the cruise.
		// [Optional]
		Rate string `json:"rate,omitempty"`

		// NumberOfNightsAtRoomRate is, for lodging, the number of nights charged at the rate
		// provided in the Rate field. For cruise, it is the length of the cruise in days.
		// [Optional]
		NumberOfNightsAtRoomRate string `json:"number_of_nights_at_room_rate,omitempty"`
	}

	// AccommodationPhone holds phone contact information for an accommodation property.
	AccommodationPhone struct {
		// CountryCode is the phone country code.
		// [Optional]
		CountryCode string `json:"country_code,omitempty"`

		// Number is the phone number.
		// [Optional]
		Number string `json:"number,omitempty"`
	}

	// AccommodationData contains information about the accommodation booked by the customer.
	AccommodationData struct {
		// Name is, for lodging, the lodging name that appears on the storefront/customer
		// receipts. For cruise, it is the ship name booked for the cruise.
		// [Optional]
		Name string `json:"name,omitempty"`

		// BookingReference is a unique identifier for the booking.
		// [Optional]
		BookingReference string `json:"booking_reference,omitempty"`

		// CheckInDate is, for lodging, the actual or scheduled date the guest checked-in. For
		// cruise, it is the cruise departure date, also known as the sail date.
		// [Optional]
		// Format: yyyy-MM-dd
		CheckInDate *common.APIShortDate `json:"check_in_date,omitempty"`

		// CheckOutDate is, for lodging, the actual or scheduled date the guest checked-out. For
		// cruise, it is the cruise return date, also known as the sail end date.
		// [Optional]
		// Format: yyyy-MM-dd
		CheckOutDate *common.APIShortDate `json:"check_out_date,omitempty"`

		// Address contains the address details of the accommodation.
		// [Optional]
		//
		// The specification defines only address_line1 and zip on this object. The wider
		// common.Address is reused for consistency with the rest of the SDK; the remaining
		// members are not read by the API on this property.
		Address *common.Address `json:"address,omitempty"`

		// State is the state or province of the address country (ISO 3166-2 code of up to two
		// alphanumeric characters).
		// [Optional]
		State string `json:"state,omitempty"`

		// Country is the ISO country code of the address.
		// [Optional]
		//
		// A free-form string rather than the common.Country enum: the specification's example is
		// the three-letter code "USA", which no alpha-2 enum can represent.
		Country string `json:"country,omitempty"`

		// City is the address city.
		// [Optional]
		City string `json:"city,omitempty"`

		// NumberOfRooms is the total number of rooms booked for the accommodation.
		// [Optional]
		// A pointer so that an explicit zero is distinguishable from "not set". With a plain
		// int and omitempty, number_of_rooms: 0 was dropped from the payload entirely, and the
		// swagger declares the field integer with no minimum, so 0 is a representable value.
		NumberOfRooms *int `json:"number_of_rooms,omitempty"`

		// Guests contains information about the guests staying at the accommodation.
		// [Optional]
		Guests []Guest `json:"guests,omitempty"`

		// Room contains information about the rooms booked by the customer.
		// [Optional]
		Room []Room `json:"room,omitempty"`

		// PropertyPhone is the property's phone information.
		// [Optional]
		PropertyPhone []AccommodationPhone `json:"property_phone,omitempty"`

		// CustomerServicePhone is the customer service phone information.
		// [Optional]
		CustomerServicePhone []AccommodationPhone `json:"customer_service_phone,omitempty"`
	}
	PartnerCustomerRiskData struct {
		Key   string `json:"key,omitempty"`
		Value string `json:"value,omitempty"`
	}

	// ProcessingSettings is the processing object shared by POST /payments
	// (PaymentRequestProcessing), POST /hosted-payments, POST /payment-links,
	// POST /payment-sessions and POST /payment-sessions/complete (PaymentInterfacesProcessing),
	// POST /payment-sessions/{id}/submit (PaymentInterfacesProcessingBase), the Previous (ABC)
	// payment requests and the payment actions response. Payment contexts use
	// contexts.PaymentContextsProcessing instead. Properties that only one of
	// PaymentRequestProcessing and PaymentInterfacesProcessing declares say so on each;
	// PaymentInterfacesProcessingBase declares only pan_preference and provision_network_token.
	ProcessingSettings struct {
		// OrderId is the number provided by the cardholder. Purchase order or invoice number
		// may be used. PaymentInterfacesProcessing allows 17 characters.
		// [Optional]
		// max 15 characters
		OrderId string `json:"order_id,omitempty"`
		// TaxAmount is the total amount of sales tax on the total purchase amount.
		// [Optional]
		// min 0
		TaxAmount float64 `json:"tax_amount"`
		// SurchargeAmount is the surcharge amount applied to the transaction in minor units by
		// the merchant.
		// [Optional]
		// Format: int64
		// min 0
		SurchargeAmount int64 `json:"surcharge_amount,omitempty"`
		// DiscountAmount is the discount amount applied to the transaction by the merchant.
		// [Optional]
		// min 0
		DiscountAmount float64 `json:"discount_amount"`
		// DutyAmount is the total charges for any import or export duty included in the
		// transaction.
		// [Optional]
		// min 0
		DutyAmount float64 `json:"duty_amount"`
		// ShippingAmount is the total freight or shipping and handling charges for the
		// transaction.
		// [Optional]
		// min 0
		ShippingAmount float64 `json:"shipping_amount"`
		// ShippingTaxAmount is the tax amount of the freight or shipping and handling charges
		// for the transaction.
		// [Optional]
		// min 0
		ShippingTaxAmount float64 `json:"shipping_tax_amount"`
		// Aft indicates if the payment is an Account Funding Transaction.
		// [Optional]
		Aft bool `json:"aft,omitempty"`
		// PreferredScheme is the preferred scheme for co-badged and PINless debit card payment
		// processing. If performing 3DS via a third party, set this value to the scheme that
		// processed 3DS.
		// Declared on PaymentRequestProcessing only.
		// [Optional]
		PreferredScheme PreferredSchema `json:"preferred_scheme,omitempty"`
		// MerchantInitiatedReason indicates the reason for a merchant-initiated payment request.
		// [Optional]
		MerchantInitiatedReason MerchantInitiatedReason `json:"merchant_initiated_reason,omitempty"`
		// CampaignId is the unique number of the campaign this payment will be running in. Only
		// required for Afterpay campaign invoices.
		// [Optional]
		CampaignId int64 `json:"campaign_id,omitempty"`
		// ProductType is the product type of the payment. Required when source.type is
		// wechatpay or sequra, optional for tamara.
		// Declared on PaymentRequestProcessing only.
		// [Optional]
		ProductType ProductType `json:"product_type,omitempty"`
		// OpenId is the value obtained from the WeChat Web Authorization API before initiating
		// Official Account or Mini Program payments. Required if source.type is wechatpay and
		// processing.product_type is Official Account or Mini Program.
		// Declared on PaymentRequestProcessing only.
		// [Optional]
		OpenId string `json:"open_id,omitempty"`
		// OriginalOrderAmount is the transaction amount of the entire order, when the payment
		// for a merchant's order is split.
		// [Optional]
		// min 0
		OriginalOrderAmount float64 `json:"original_order_amount"`
		// ReceiptId is the merchant receipt ID.
		// [Optional]
		// max 32 characters
		ReceiptId string `json:"receipt_id,omitempty"`
		// TerminalType is the client-side terminal type: a website opened in a PC browser or a
		// mobile browser, or a mobile application. The API default is WEB.
		// Declared on PaymentRequestProcessing only.
		// [Optional]
		TerminalType TerminalType `json:"terminal_type,omitempty" default:"WEB"`
		// OsType is required when terminal_type is not WEB.
		// Declared on PaymentRequestProcessing only.
		// [Optional]
		OsType OsType `json:"os_type,omitempty"`
		// InvoiceId is the invoice ID number.
		// [Optional]
		// max 127 characters
		InvoiceId string `json:"invoice_id,omitempty"`
		// BrandName is the label that overrides the business name in the PayPal account on the
		// PayPal pages. Declared on PaymentInterfacesProcessing and PaymentContextProcessing,
		// not on PaymentRequestProcessing.
		// [Optional]
		// max 127 characters
		BrandName string `json:"brand_name,omitempty"`
		// Locale is the language and region of the customer in ISO 639-2 language code; the
		// value consists of language-country.
		// [Optional]
		// Pattern: ^[a-z]{2}(?:-[A-Z][a-z]{3})?(?:-(?:[A-Z]{2}))?$
		// min 2 characters
		// max 10 characters
		Locale string `json:"locale,omitempty"`
		// ShippingPreference is declared on PaymentContextProcessing only, which this SDK models
		// as contexts.PaymentContextsProcessing; no schema of the operations using this struct
		// declares it. Retained for backwards compatibility.
		// [Optional]
		// One of: no_shipping, set_provided_address, get_from_file
		ShippingPreference ShippingPreference `json:"shipping_preference,omitempty"`

		// UserAction is declared on PaymentContextProcessing only, which this SDK models as
		// contexts.PaymentContextsProcessing; no schema of the operations using this struct
		// declares it. Required by PayPal to have an appropriate payment flow. Retained for
		// backwards compatibility.
		// [Optional]
		// One of: pay_now, continue
		UserAction UserAction `json:"user_action,omitempty"`
		// SetTransactionContext is not in the current specification, neither NAS nor
		// Previous (ABC). The gateway discards it. Retained for backwards compatibility.
		SetTransactionContext []map[string]string `json:"set_transaction_context,omitempty"`

		// AirlineData contains information about the airline ticket and flights booked by the
		// customer.
		// [Optional]
		AirlineData []AirlineData `json:"airline_data,omitempty"`
		// AccommodationData contains information about the accommodation booked by the
		// customer.
		// [Optional]
		AccommodationData []AccommodationData `json:"accommodation_data,omitempty"`
		// OtpValue is the one time password sent to the customer by SMS. Declared on the
		// payment contexts payment request and on the capture request, not on
		// PaymentRequestProcessing.
		// [Optional]
		// max 50 characters
		OtpValue string `json:"otp_value,omitempty"`
		// PurchaseCountry is the two-letter ISO country code of the purchase country. If you
		// are a Visa-registered ramp provider operating with affiliates, this field is
		// required.
		// [Optional]
		// max 2 characters
		PurchaseCountry common.Country `json:"purchase_country,omitempty"`
		// CustomPaymentMethodIds (promo codes) defines which of the configured payment options
		// within a payment category (pay_later, pay_over_time, etc.) should be shown for this
		// purchase. Declared on PaymentInterfacesProcessing and PaymentContextProcessing, not
		// on PaymentRequestProcessing.
		// [Optional]
		CustomPaymentMethodIds []string `json:"custom_payment_method_ids,omitempty"`
		// MerchantCallbackUrl is a URL which you can use to notify the customer that the order
		// has been created.
		// [Optional]
		MerchantCallbackUrl string `json:"merchant_callback_url,omitempty"`
		// ShippingDelay is not in the current specification, neither NAS nor Previous (ABC).
		// The gateway discards it. Retained for backwards compatibility.
		ShippingDelay int64 `json:"shipping_delay,omitempty"`

		// ShippingInfo is not in the current specification, neither NAS nor Previous (ABC).
		// The gateway discards it. Retained for backwards compatibility.
		ShippingInfo string `json:"shipping_info,omitempty"`
		// LineOfBusiness is the line of business that the payment is associated with (Beta).
		// [Optional]
		LineOfBusiness string `json:"line_of_business,omitempty"`
		// PanPreference specifies the preferred type of Primary Account Number (PAN) for the
		// payment: dpan for the Checkout.com Network Token, fpan for the full card number.
		// Only works for source.type cards, instruments and tokens.
		// [Optional]
		PanPreference PanProcessedType `json:"pan_preference,omitempty"`
		// ServiceType specifies which ACH service to use for the payment, if source.type is
		// ach.
		// Declared on PaymentRequestProcessing only.
		// [Optional]
		ServiceType ServiceType `json:"service_type,omitempty"`
		// ProvisionNetworkToken indicates whether to provision a network token for the payment.
		// The API default is true: leave it nil to apply the default, or set it explicitly,
		// for example checkout.Bool(false) to opt out of provisioning for this payment.
		// [Optional]
		ProvisionNetworkToken *bool `json:"provision_network_token,omitempty"`
		// SenderInformation is Previous API (ABC) only and is absent from every specification
		// available to this workspace, under both "senderInformation" and "sender_information",
		// including the live API reference. No processing schema declares a sender property of
		// any kind; the current API carries sender details in the top level "sender" object on
		// the payment request. Deprecated in practice.
		//
		// The camelCase JSON tag is long standing and is left exactly as it is. It has never been
		// confirmed against a live ABC endpoint, so treat it as unverified rather than correct,
		// and do not change it in either direction without such a confirmation.
		SenderInformation *SenderInformation `json:"senderInformation,omitempty"`

		// Purpose is not declared on any processing schema in either specification. The name
		// appears elsewhere in the spec (files, EPS sources, payment setups) on unrelated
		// objects. The gateway discards it here. Retained for backwards compatibility.
		Purpose string `json:"purpose,omitempty"`

		// Dlocal is Previous API (ABC) only; it is absent from the NAS processing schemas.
		Dlocal *DLocalProcessingSettings `json:"dlocal,omitempty"`
		// PartnerCustomerRiskData holds merchant-specific key and value data for the
		// transaction. Declared on PaymentInterfacesProcessing and PaymentContextProcessing,
		// not on PaymentRequestProcessing.
		// [Optional]
		PartnerCustomerRiskData *PartnerCustomerRiskData `json:"partner_customer_risk_data,omitempty"`
		// AffiliateId is the unique identifier for Visa-registered ramp providers. Must only
		// contain alphanumeric characters. Required for Visa-registered ramp providers
		// operating with affiliates.
		// [Optional]
		// Pattern: ^[a-zA-Z0-9]{1,15}$
		// max 15 characters
		AffiliateId string `json:"affiliate_id,omitempty"`
		// AffiliateUrl is the affiliate URL. Required for Visa-registered ramp providers
		// operating with affiliates.
		// [Optional]
		AffiliateUrl string `json:"affiliate_url,omitempty"`
		// PartnerCode is the customer's 6-digit Blik code. Required when source.type is blik
		// and merchant_initiated is false (for example Regular payments and the initial
		// payment of a Recurring agreement).
		// Declared on PaymentRequestProcessing only.
		// [Optional]
		// Pattern: ^\d{6}$
		// min 6 characters
		// max 6 characters
		PartnerCode string `json:"partner_code,omitempty"`
		// SchemeTransactionLinkId is the scheme transaction link identifier.
		// Declared on PaymentRequestProcessing only.
		// [Optional]
		SchemeTransactionLinkId string `json:"scheme_transaction_link_id,omitempty"`

		// Aggregator is the aggregator information for this payment.
		// [Optional]
		Aggregator *Aggregator `json:"aggregator,omitempty"`

		// CardType specifies whether to process the payment as a credit or debit transaction,
		// if a combo card is used. Required for domestic payments in Brazil.
		// Declared on PaymentRequestProcessing only.
		// [Optional]
		// One of: credit, debit
		//
		// Deliberately not common.CardType: that enum carries the card-metadata values
		// (CREDIT, DEBIT, PREPAID, ...) in upper case, while this property is the lower-case
		// processing enum. Reusing it would put "CREDIT" on the wire where the API expects
		// "credit".
		CardType ProcessingCardType `json:"card_type,omitempty"`

		// ForeignRetailerAmount is the foreign retailer amount the merchant applied to the
		// transaction, in the minor currency unit.
		// Declared on PaymentRequestProcessing only.
		// [Optional]
		// min 0
		ForeignRetailerAmount int64 `json:"foreign_retailer_amount,omitempty"`

		// ReconciliationId is the transaction identifier used to track a payment request.
		// [Optional]
		ReconciliationId string `json:"reconciliation_id,omitempty"`
	}

	ThreeDsEnrollment struct {
		Downgraded    bool                    `json:"downgraded,omitempty"`
		Enrolled      ThreeDsEnrollmentStatus `json:"enrolled,omitempty"`
		UpgradeReason string                  `json:"upgrade_reason,omitempty"`
	}

	RiskAssessment struct {
		Flagged bool    `json:"flagged,omitempty"`
		Score   float64 `json:"score,omitempty"`
	}

	// Aggregator holds information about the payment aggregator.
	Aggregator struct {
		// SubMerchantId is the sub-merchant ID.
		// [Optional]
		SubMerchantId string `json:"sub_merchant_id,omitempty"`
		// AggregatorIdVisa is the Visa identifier for the payment aggregator.
		// [Optional]
		AggregatorIdVisa string `json:"aggregator_id_visa,omitempty"`
		// AggregatorIdMc is the Mastercard identifier for the payment aggregator.
		// [Optional]
		AggregatorIdMc string `json:"aggregator_id_mc,omitempty"`
	}

	// PaymentProcessing represents the processing object returned by POST /payments
	// (PaymentResponse.processing). It is a distinct schema from ProcessingData,
	// which is returned by GET /payments/{id}.
	PaymentProcessing struct {
		// RetrievalReferenceNumber is a unique identifier for the authorization that is
		// submitted to the card scheme during processing.
		// [Optional]
		RetrievalReferenceNumber string `json:"retrieval_reference_number,omitempty"`
		// AcquirerTransactionId is a unique identifier for the transaction generated by the acquirer.
		// [Optional]
		AcquirerTransactionId string `json:"acquirer_transaction_id,omitempty"`
		// RecommendationCode is a code representing the follow-up action to take with the
		// payment, as recommended by Checkout.com.
		// [Optional]
		RecommendationCode string `json:"recommendation_code,omitempty"`
		// Scheme is the scheme the transaction was processed with.
		// [Optional]
		Scheme string `json:"scheme,omitempty"`
		// PartnerMerchantAdviceCode is the Merchant Advice Code (MAC) provided by Mastercard,
		// which contains additional information about the transaction. For declined
		// transactions it also indicates whether the payment can be retried and how long to wait.
		// [Optional]
		PartnerMerchantAdviceCode string `json:"partner_merchant_advice_code,omitempty"`
		// PartnerResponseCode is the original authorization response code sent by the scheme,
		// also referred to as the raw response code. It differs from RecommendationCode, which
		// is provided by Checkout.com and is standardized across all schemes.
		// [Optional]
		PartnerResponseCode string `json:"partner_response_code,omitempty"`
		// PartnerOrderId is the unique order identification of an Afterpay payment.
		// [Optional]
		PartnerOrderId string `json:"partner_order_id,omitempty"`
		// PartnerPaymentId is the unique identification of a payment provided by partner.
		// [Optional]
		PartnerPaymentId string `json:"partner_payment_id,omitempty"`
		// PartnerStatus is the status of a payment provided by partner.
		// [Optional]
		PartnerStatus string `json:"partner_status,omitempty"`
		// PartnerTransactionId is the unique transaction identification provided by partner.
		// [Optional]
		PartnerTransactionId string `json:"partner_transaction_id,omitempty"`
		// PartnerSessionId is the partner session identifier associated with the payment.
		// Not documented in the public spec for this response, kept for backward compatibility.
		// [Optional]
		PartnerSessionId string `json:"partner_session_id,omitempty"`
		// PartnerErrorCodes are the error codes provided by partner.
		// [Optional]
		PartnerErrorCodes []string `json:"partner_error_codes,omitempty"`
		// PartnerErrorMessage is the error description provided by partner.
		// [Optional]
		PartnerErrorMessage string `json:"partner_error_message,omitempty"`
		// PartnerAuthorizationCode is the authorization code provided by partner.
		// [Optional]
		PartnerAuthorizationCode string `json:"partner_authorization_code,omitempty"`
		// PartnerAuthorizationResponseCode is the authorization response code provided by partner.
		// [Optional]
		PartnerAuthorizationResponseCode string `json:"partner_authorization_response_code,omitempty"`
		// SurchargeAmount is the surcharge amount applied to the transaction in minor units.
		// [Optional]
		// >= 0
		SurchargeAmount int64 `json:"surcharge_amount,omitempty"`
		// PanTypeProcessed is the type of Primary Account Number (PAN) used for the payment.
		// DPAN indicates a network token was used, FPAN indicates the full card was used.
		// [Optional]
		// Enum: "fpan" "dpan"
		PanTypeProcessed PanProcessedType `json:"pan_type_processed,omitempty"`
		// FallbackSourceUsed indicates whether the fallback_source field was used for the payment.
		// [Optional]
		FallbackSourceUsed bool `json:"fallback_source_used,omitempty"`
		// CkoNetworkTokenAvailable is the flag indicating if a Checkout Network Token was
		// available for the payment.
		// [Optional]
		CkoNetworkTokenAvailable bool `json:"cko_network_token_available"`
		// PurchaseCountry is the country where the purchase was made, as an ISO 3166-1
		// alpha-2 country code.
		// [Optional]
		// <= 2 characters
		PurchaseCountry common.Country `json:"purchase_country,omitempty"`
		// ForeignRetailerAmount is the foreign retailer amount the merchant applied to the
		// transaction, in the minor currency unit.
		// [Optional]
		// >= 0
		ForeignRetailerAmount int64 `json:"foreign_retailer_amount,omitempty"`
		// SchemeMerchantId is the merchant identifier that was configured with the scheme
		// and used for the payment.
		// [Optional]
		SchemeMerchantId string `json:"scheme_merchant_id,omitempty"`
		// ReconciliationId is the transaction identifier used to track a payment request.
		// [Optional]
		ReconciliationId string `json:"reconciliation_id,omitempty"`
		// Aggregator holds the aggregator information for this payment.
		// [Optional]
		Aggregator *Aggregator `json:"aggregator,omitempty"`
		// PartnerClientToken is the client token returned by the partner for client-side
		// initialization.
		// Not documented in the public spec for this response, kept for backward compatibility.
		// [Optional]
		PartnerClientToken string `json:"partner_client_token,omitempty"`
		// ContinuationPayload is a payload used to continue processing for multi-step payment flows.
		// Not documented in the public spec for this response, kept for backward compatibility.
		// [Optional]
		ContinuationPayload string `json:"continuation_payload,omitempty"`
		// Pun is the Payment Unique Number (PUN) assigned to the payment.
		// Not documented in the public spec for this response, kept for backward compatibility.
		// [Optional]
		Pun string `json:"pun,omitempty"`
		// MerchantCategoryCode is the merchant category code (MCC) associated with the payment.
		// Not documented in the public spec for this response, kept for backward compatibility.
		// [Optional]
		MerchantCategoryCode string `json:"merchant_category_code,omitempty"`
		// SchemeTransactionLinkId is the scheme transaction link identifier. Returned for
		// Mastercard transactions when the scheme provides a link identifier that ties
		// together related transactions on the network.
		// [Optional]
		SchemeTransactionLinkId string `json:"scheme_transaction_link_id,omitempty"`
	}

	// PaymentRetryResponse is the configuration relating to asynchronous retries. It models both
	// RetryPostResponse (POST /payments) and RetryGetResponse (GET /payments/{id}); AttemptsMade is
	// only returned by GET /payments/{id}.
	PaymentRetryResponse struct {
		// Enabled indicates whether asynchronous retries are enabled for the payment.
		// [Required]
		Enabled bool `json:"enabled"`
		// AttemptsMade is the number of retries attempted so far. Only returned by GET /payments/{id}.
		// [Optional]
		// min 0
		AttemptsMade int `json:"attempts_made,omitempty"`
		// MaxAttempts is the maximum number of authorization retry attempts, excluding the initial authorization.
		// [Optional]
		// min 1
		// max 15
		// Default: 6
		MaxAttempts int `json:"max_attempts,omitempty"`
		// EndsOn is the date on which the retry schedule expires, in ISO 8601 format.
		// [Optional]
		// Format: date-time
		EndsOn *time.Time `json:"ends_on,omitempty"`
		// NextAttemptOn is the date on which the next authorization attempt will take place, in ISO 8601 format.
		// [Optional]
		// Format: date-time
		NextAttemptOn *time.Time `json:"next_attempt_on,omitempty"`
	}

	ThreeDsData struct {
		Downgraded                 bool      `json:"downgraded,omitempty"`
		Enrolled                   string    `json:"enrolled,omitempty"`
		UpgradeReason              string    `json:"upgrade_reason,omitempty"`
		SignatureValid             string    `json:"signature_valid,omitempty"`
		AuthenticationResponse     string    `json:"authentication_response,omitempty"`
		AuthenticationStatusReason string    `json:"authentication_status_reason,omitempty"`
		Cryptogram                 string    `json:"cryptogram,omitempty"`
		Xid                        string    `json:"xid,omitempty"`
		Version                    string    `json:"version,omitempty"`
		Exemption                  Exemption `json:"exemption,omitempty"`
		ExemptionApplied           string    `json:"exemption_applied,omitempty"`
		Challenged                 bool      `json:"challenged,omitempty"`
	}

	PaymentActionSummary struct {
		Id              string     `json:"id,omitempty"`
		Type            ActionType `json:"type,omitempty"`
		ResponseCode    string     `json:"response_code,omitempty"`
		ResponseSummary string     `json:"response_summary,omitempty"`
	}

	Processing struct {
		AcquirerReferenceNumber  string     `json:"acquirer_reference_number,omitempty"`
		RetrievalReferenceNumber ActionType `json:"retrieval_reference_number,omitempty"`
		AcquirerTransactionId    string     `json:"acquirer_transaction_id,omitempty"`
	}

	Installments struct {
		Count string `json:"count,omitempty"`
	}

	SenderInformation struct {
		Reference     string         `json:"reference,omitempty"`
		FirstName     string         `json:"firstName,omitempty"`
		LastName      string         `json:"lastName,omitempty"`
		Dob           string         `json:"dob,omitempty"`
		Address       string         `json:"address,omitempty"`
		City          string         `json:"city,omitempty"`
		State         string         `json:"state,omitempty"`
		Country       common.Country `json:"country,omitempty"`
		PostalCode    string         `json:"postalCode,omitempty"`
		SourceOfFunds string         `json:"sourceOfFunds,omitempty"`
		Purpose       string         `json:"purpose,omitempty"`
	}

	DLocalProcessingSettings struct {
		Country      common.Country `json:"country,omitempty"`
		Payer        Payer          `json:"payer,omitempty"`
		Installments *Installments  `json:"installments,omitempty"`
	}

	Product struct {
		Type           ItemType    `json:"type,omitempty"`
		SubType        ItemSubType `json:"sub_type,omitempty"`
		Name           string      `json:"name,omitempty"`
		Quantity       int         `json:"quantity,omitempty"`
		UnitPrice      int         `json:"unit_price"`
		Price          int         `json:"price"`
		Reference      string      `json:"reference,omitempty"`
		CommodityCode  string      `json:"commodity_code,omitempty"`
		UnitOfMeasure  string      `json:"unit_of_measure,omitempty"`
		TotalAmount    int64       `json:"total_amount,omitempty"`
		TaxRate        int64       `json:"tax_rate,omitempty"`
		TaxAmount      int64       `json:"tax_amount,omitempty"`
		DiscountAmount int64       `json:"discount_amount,omitempty"`
		WxpayGoodsId   string      `json:"wxpay_goods_id,omitempty"`
		Url            string      `json:"url,omitempty"`
		ImageUrl       string      `json:"image_url,omitempty"`

		// ServiceEndsOn is the maximum date for the service to be rendered or ended.
		// Required if source.type is sequra and type is digital.
		// [Optional]
		// Format: yyyy-MM-dd
		ServiceEndsOn *common.APIShortDate `json:"service_ends_on,omitempty"`

		Sku string `json:"sku,omitempty"`
	}

	BillingInformation struct {
		Address *common.Address `json:"address,omitempty"`
		Phone   *common.Phone   `json:"phone,omitempty"`
	}

	RefundOrder struct {
		Name           string `json:"name,omitempty"`
		Quantity       int64  `json:"quantity,omitempty"`
		UnitPrice      int64  `json:"unit_price,omitempty"`
		Reference      string `json:"reference,omitempty"`
		CommodityCode  string `json:"commodity_code,omitempty"`
		UnitOfMeasure  string `json:"unit_of_measure,omitempty"`
		TotalAmount    int64  `json:"total_amount,omitempty"`
		TaxAmount      int64  `json:"tax_amount,omitempty"`
		DiscountAmount int64  `json:"discount_amount,omitempty"`
		WxpayGoodsId   string `json:"wxpay_goods_id,omitempty"`
		ImageUrl       string `json:"image_url,omitempty"`
		Url            string `json:"url,omitempty"`
		Type           string `json:"type,omitempty"`

		// ServiceEndsOn is the maximum date for the service to be rendered or ended.
		// Required if source.type is sequra and type is digital.
		// [Optional]
		// Format: yyyy-MM-dd
		ServiceEndsOn *common.APIShortDate `json:"service_ends_on,omitempty"`
	}

	PaymentMethodDetails struct {
		DisplayName string `json:"display_name,omitempty"`
		Type        string `json:"type,omitempty"`
		Network     string `json:"network,omitempty"`
	}

	Applepay struct {
		AccountHolder       *common.AccountHolder   `json:"account_holder,omitempty"`
		StorePaymentDetails StorePaymentDetailsType `json:"store_payment_details,omitempty"`
		TotalType           string                  `json:"total_type,omitempty"`
	}

	Card struct {
		AccountHolder       *common.AccountHolder   `json:"account_holder,omitempty"`
		StorePaymentDetails StorePaymentDetailsType `json:"store_payment_details,omitempty"`
	}

	Googlepay struct {
		AccountHolder       *common.AccountHolder   `json:"account_holder,omitempty"`
		StorePaymentDetails StorePaymentDetailsType `json:"store_payment_details,omitempty"`
		TotalPriceStatus    string                  `json:"total_price_status,omitempty"`
	}

	StoredCard struct {
		CustomerId          string   `json:"customer_id,omitempty"`
		InstrumentIds       []string `json:"instrument_ids,omitempty"`
		DefaultInstrumentId string   `json:"default_instrument_id,omitempty"`
	}

	PaymentMethodConfiguration struct {
		Applepay   *Applepay   `json:"applepay,omitempty"`
		Card       *Card       `json:"card,omitempty"`
		Googlepay  *Googlepay  `json:"googlepay,omitempty"`
		StoredCard *StoredCard `json:"stored_card,omitempty"`
	}

	PaymentInstruction struct {
		Purpose PaymentPurposeType `json:"purpose,omitempty"`
	}

	PaymentPlan struct {
		//Recurring
		AmountVariability AmountVariabilityType `json:"amount_variability,omitempty"`

		//Installment
		Financing bool  `json:"financing,omitempty" default:"false"`
		Amount    int64 `json:"amount,omitempty"`

		//Common
		DaysBetweenPayments   int    `json:"days_between_payments,omitempty"`
		TotalNumberOfPayments int    `json:"total_number_of_payments,omitempty"`
		CurrentPaymentNumber  int    `json:"current_payment_number,omitempty"`
		Expiry                string `json:"expiry,omitempty"`
		Name                  string `json:"name,omitempty"`
		StartDate             string `json:"start_date,omitempty"`
	}
)

// Request
type (
	RefundRequest struct {
		Amount    int64                  `json:"amount,omitempty"`
		Reference string                 `json:"reference,omitempty"`
		Metadata  map[string]interface{} `json:"metadata,omitempty"`
		// Not available on Previous
		AmountAllocations []common.AmountAllocations `json:"amount_allocations,omitempty"`
		CaptureActionId   string                     `json:"capture_action_id,omitempty"`
		Destination       *common.Destination        `json:"destination,omitempty"`
		Items             []RefundOrder              `json:"items,omitempty"`
	}

	VoidRequest struct {
		// Amount to void (min 0, max 9999999999). If not specified, the full payment
		// amount is voided. A pointer so an explicit 0, which the spec allows, is
		// distinguishable from the field not being set.
		Amount    *int64                 `json:"amount,omitempty"`
		Reference string                 `json:"reference,omitempty"`
		Metadata  map[string]interface{} `json:"metadata,omitempty"`
	}

	CancellationRequest struct {
		Reference string `json:"reference,omitempty"`
	}

	PaymentReversalRequest struct {
		Amount    int64                  `json:"amount,omitempty"`
		Reference string                 `json:"reference,omitempty"`
		Metadata  map[string]interface{} `json:"metadata,omitempty"`
	}

	QueryRequest struct {
		Limit     int    `url:"limit,10"`
		Skip      int    `url:"skip,0"`
		Reference string `url:"reference,omitempty"`
	}
)

// Response
type (
	CaptureResponse struct {
		HttpMetadata common.HttpMetadata
		ActionId     string                 `json:"action_id,omitempty"`
		Reference    string                 `json:"reference,omitempty"`
		Links        map[string]common.Link `json:"_links"`
	}

	RefundResponse struct {
		HttpMetadata common.HttpMetadata
		ActionId     string                 `json:"action_id,omitempty"`
		Reference    string                 `json:"reference,omitempty"`
		Links        map[string]common.Link `json:"_links"`
	}

	VoidResponse struct {
		HttpMetadata common.HttpMetadata
		ActionId     string                 `json:"action_id,omitempty"`
		Reference    string                 `json:"reference,omitempty"`
		Links        map[string]common.Link `json:"_links"`
	}

	CancellationResponse struct {
		HttpMetadata common.HttpMetadata
		ActionId     string                 `json:"action_id,omitempty"`
		Reference    string                 `json:"reference,omitempty"`
		Links        map[string]common.Link `json:"_links"`
	}

	PaymentReversalResponse struct {
		HttpMetadata common.HttpMetadata
		ActionId     string                 `json:"action_id,omitempty"`
		Reference    string                 `json:"reference,omitempty"`
		ActionType   string                 `json:"action_type,omitempty"`
		Links        map[string]common.Link `json:"_links"`
	}

	ProcessingData struct {
		PreferredScheme   PreferredSchema `json:"preferred_scheme,omitempty"`
		AppId             string          `json:"app_id,omitempty"`
		PartnerCustomerId string          `json:"partner_customer_id,omitempty"`
		PartnerPaymentId  string          `json:"partner_payment_id,omitempty"`
		TaxAmount         float64         `json:"tax_amount,omitempty"`
		// PurchaseCountry is declared on the request processing schemas
		// (PaymentRequestProcessing, PaymentInterfacesProcessing) and on PaymentResponse
		// .processing, not on ProcessingData. Kept because the API echoes it; see
		// PaymentProcessing for the response shape that declares it.
		PurchaseCountry          common.Country `json:"purchase_country,omitempty"`
		Locale                   string         `json:"locale,omitempty"`
		RetrievalReferenceNumber string         `json:"retrieval_reference_number,omitempty"`
		// RecommendationCode is declared on PaymentResponse.processing and
		// AuthorizationResponse.processing, not on ProcessingData. The field is real; only its
		// placement here is beyond the schema. See PaymentProcessing.RecommendationCode.
		RecommendationCode               string   `json:"recommendation_code,omitempty"`
		PartnerOrderId                   string   `json:"partner_order_id,omitempty"`
		PartnerStatus                    string   `json:"partner_status,omitempty"`
		PartnerTransactionId             string   `json:"partner_transaction_id,omitempty"`
		PartnerErrorCodes                []string `json:"partner_error_codes,omitempty"`
		PartnerErrorMessage              string   `json:"partner_error_message,omitempty"`
		PartnerAuthorizationCode         string   `json:"partner_authorization_code,omitempty"`
		PartnerAuthorizationResponseCode string   `json:"partner_authorization_response_code,omitempty"`
		// FraudStatus is not in the current specification: zero occurrences in either NAS or
		// Previous (ABC). Retained for backwards compatibility. Prefer PartnerFraudStatus,
		// which the spec does declare.
		FraudStatus string `json:"fraud_status,omitempty"`
		// ProviderAuthorizedPaymentMethod is not in the current specification: zero
		// occurrences in either NAS or Previous (ABC). Retained for backwards compatibility.
		ProviderAuthorizedPaymentMethod *ProviderAuthorizedPaymentMethod `json:"provider_authorized_payment_method,omitempty"`
		CustomPaymentMethodIds          []string                         `json:"custom_payment_method_ids,omitempty"`
		Aft                             bool                             `json:"aft,omitempty"`
		MerchantCategoryCode            string                           `json:"merchant_category_code,omitempty"`
		SchemeMerchantId                string                           `json:"scheme_merchant_id,omitempty"`
		PanTypeProcessed                PanProcessedType                 `json:"pan_type_processed,omitempty"`
		// CkoNetworkTokenAvailable is declared at the top level of PaymentDetails, not under
		// processing, so this copy never populates from a GET /payments/{id} response. Read it
		// from nas.GetPaymentResponse.CkoNetworkTokenAvailable instead. Retained for
		// backwards compatibility.
		CkoNetworkTokenAvailable  bool                `json:"cko_network_token_available,omitempty"`
		FallbackSourceUsed        bool                `json:"fallback_source_used,omitempty"`
		FailureCode               string              `json:"failure_code,omitempty"`
		PartnerCode               string              `json:"partner_code,omitempty"`
		PartnerResponseCode       string              `json:"partner_response_code,omitempty"`
		Scheme                    string              `json:"scheme,omitempty"`
		PartnerFraudStatus        string              `json:"partner_fraud_status,omitempty"`
		PartnerMerchantAdviceCode string              `json:"partner_merchant_advice_code,omitempty"`
		AccommodationData         []AccommodationData `json:"accommodation_data,omitempty"`
		AirlineData               []AirlineData       `json:"airline_data,omitempty"`
		SchemeTransactionLinkId   string              `json:"scheme_transaction_link_id,omitempty"`
	}

	ProviderAuthorizedPaymentMethod struct {
		Type                 string `json:"type,omitempty"`
		Description          string `json:"description,omitempty"`
		NumberOfInstallments int64  `json:"number_of_installments,omitempty"`
		NumberOfDays         int64  `json:"number_of_days,omitempty"`
	}
)

type (
	DestinationTypeMapping struct {
		Destination string `json:"destination"`
	}

	SenderTypeMapping struct {
		Sender string `json:"sender"`
	}

	Subscription struct {
		Id string `json:"id,omitempty"`
	}

	TrackingInfo struct {
		ShippingCompany       string `json:"shipping_company,omitempty"`
		TrackingNumber        string `json:"tracking_number,omitempty"`
		TrackingUri           string `json:"tracking_uri,omitempty"`
		ReturnShippingCompany string `json:"return_shipping_company,omitempty"`
		ReturnTrackingNumber  string `json:"return_tracking_number,omitempty"`
		ReturnTrackingUri     string `json:"return_tracking_uri,omitempty"`
	}

	CaptureShipping struct {
		Address        *common.Address `json:"address,omitempty"`
		Phone          *common.Phone   `json:"phone,omitempty"`
		FromAddressZip string          `json:"from_address_zip,omitempty"`
		TrackingInfo   []TrackingInfo  `json:"tracking_info,omitempty"`
	}

	CaptureProcessingSettings struct {
		OrderId               string         `json:"order_id,omitempty"`
		OtpValue              string         `json:"otp_value,omitempty"`
		TaxAmount             float64        `json:"tax_amount,omitempty"`
		SurchargeAmount       int64          `json:"surcharge_amount,omitempty"`
		DiscountAmount        float64        `json:"discount_amount,omitempty"`
		DutyAmount            float64        `json:"duty_amount,omitempty"`
		ShippingAmount        float64        `json:"shipping_amount,omitempty"`
		ShippingTaxAmount     float64        `json:"shipping_tax_amount,omitempty"`
		PurchaseCountry       common.Country `json:"purchase_country,omitempty"`
		ForeignRetailerAmount int64          `json:"foreign_retailer_amount,omitempty"`
	}
)
