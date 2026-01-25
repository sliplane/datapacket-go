package datapacket

import "time"

type DateTime time.Time
type Decimal string

type ErrorCode string

const (
	ErrorCodeBadRequest                     ErrorCode = "BAD_REQUEST"
	ErrorCodeGraphQLValidationFailed        ErrorCode = "GRAPHQL_VALIDATION_FAILED"
	ErrorCodeNotAuthorized                  ErrorCode = "NOT_AUTHORIZED"
	ErrorCodeValidationFailed               ErrorCode = "VALIDATION_FAILED"
	ErrorCodeNotFound                       ErrorCode = "NOT_FOUND"
	ErrorCodeInternalServerError            ErrorCode = "INTERNAL_SERVER_ERROR"
	ErrorCodeReverseDNSAPINotAvailable      ErrorCode = "REVERSE_DNS_API_NOT_AVAILABLE"
	ErrorCodeInsufficientCreditBalance      ErrorCode = "INSUFFICIENT_CREDIT_BALANCE"
	ErrorCodeOutOfStock                     ErrorCode = "OUT_OF_STOCK"
	ErrorCodeDailyProvisioningQuotaExceeded ErrorCode = "DAILY_PROVISIONING_QUOTA_EXCEEDED"
)

type SubscriptionType string

const (
	SubscriptionTypePrepaid  SubscriptionType = "PREPAID"
	SubscriptionTypePostpaid SubscriptionType = "POSTPAID"
	SubscriptionTypeTrial    SubscriptionType = "TRIAL"
)

type Currency string

const (
	CurrencyUSD Currency = "USD"
	CurrencyGBP Currency = "GBP"
	CurrencyEUR Currency = "EUR"
)

type BillingIntervalUnit string

const (
	BillingIntervalUnitMonth BillingIntervalUnit = "MONTH"
	BillingIntervalUnitYear  BillingIntervalUnit = "YEAR"
	BillingIntervalUnitDay   BillingIntervalUnit = "DAY"
)

type SubscriptionItemType string

const (
	SubscriptionItemTypeServer  SubscriptionItemType = "SERVER"
	SubscriptionItemTypeIP      SubscriptionItemType = "IP"
	SubscriptionItemTypeFee     SubscriptionItemType = "FEE"
	SubscriptionItemTypeDDoS    SubscriptionItemType = "DDOS"
	SubscriptionItemTypeTraffic SubscriptionItemType = "TRAFFIC"
	SubscriptionItemTypeOther   SubscriptionItemType = "OTHER"
)

type Region string

const (
	RegionMEA Region = "MEA"
	RegionLA  Region = "LA"
	RegionAP  Region = "AP"
	RegionNA  Region = "NA"
	RegionEU  Region = "EU"
)

type LocationIdentifier string

const (
	LocationAmsterdam    LocationIdentifier = "AMSTERDAM"
	LocationAshburn      LocationIdentifier = "ASHBURN"
	LocationAthens       LocationIdentifier = "ATHENS"
	LocationAtlanta      LocationIdentifier = "ATLANTA"
	LocationAuckland     LocationIdentifier = "AUCKLAND"
	LocationBerlin       LocationIdentifier = "BERLIN"
	LocationBogota       LocationIdentifier = "BOGOTA"
	LocationBordeaux     LocationIdentifier = "BORDEAUX"
	LocationBoston       LocationIdentifier = "BOSTON"
	LocationBratislava   LocationIdentifier = "BRATISLAVA"
	LocationBrussels     LocationIdentifier = "BRUSSELS"
	LocationBucharest    LocationIdentifier = "BUCHAREST"
	LocationBudapest     LocationIdentifier = "BUDAPEST"
	LocationBuenosAires  LocationIdentifier = "BUENOS_AIRES"
	LocationChicago      LocationIdentifier = "CHICAGO"
	LocationCopenhagen   LocationIdentifier = "COPENHAGEN"
	LocationDallas       LocationIdentifier = "DALLAS"
	LocationDenver       LocationIdentifier = "DENVER"
	LocationDublin       LocationIdentifier = "DUBLIN"
	LocationFrankfurt    LocationIdentifier = "FRANKFURT"
	LocationFujairah     LocationIdentifier = "FUJAIRAH"
	LocationHongKong     LocationIdentifier = "HONG_KONG"
	LocationHouston      LocationIdentifier = "HOUSTON"
	LocationIstanbul     LocationIdentifier = "ISTANBUL"
	LocationJohannesburg LocationIdentifier = "JOHANNESBURG"
	LocationKualaLumpur  LocationIdentifier = "KUALA_LUMPUR"
	LocationKyiv         LocationIdentifier = "KYIV"
	LocationLagos        LocationIdentifier = "LAGOS"
	LocationLima         LocationIdentifier = "LIMA"
	LocationLisbon       LocationIdentifier = "LISBON"
	LocationLondon       LocationIdentifier = "LONDON"
	LocationLosAngeles   LocationIdentifier = "LOS_ANGELES"
	LocationMadrid       LocationIdentifier = "MADRID"
	LocationManchester   LocationIdentifier = "MANCHESTER"
	LocationMarseille    LocationIdentifier = "MARSEILLE"
	LocationMcAllen      LocationIdentifier = "MCALLEN"
	LocationMelbourne    LocationIdentifier = "MELBOURNE"
	LocationMiami        LocationIdentifier = "MIAMI"
	LocationMilan        LocationIdentifier = "MILAN"
	LocationMontreal     LocationIdentifier = "MONTREAL"
	LocationNewYork      LocationIdentifier = "NEW_YORK"
	LocationOslo         LocationIdentifier = "OSLO"
	LocationPalermo      LocationIdentifier = "PALERMO"
	LocationParis        LocationIdentifier = "PARIS"
	LocationPrague       LocationIdentifier = "PRAGUE"
	LocationQueretaro    LocationIdentifier = "QUERETARO"
	LocationSanJose      LocationIdentifier = "SAN_JOSE"
	LocationSantiago     LocationIdentifier = "SANTIAGO"
	LocationSaoPaulo     LocationIdentifier = "SAO_PAULO"
	LocationSeattle      LocationIdentifier = "SEATTLE"
	LocationSeoul        LocationIdentifier = "SEOUL"
	LocationSingapore    LocationIdentifier = "SINGAPORE"
	LocationSofia        LocationIdentifier = "SOFIA"
	LocationStockholm    LocationIdentifier = "STOCKHOLM"
	LocationSydney       LocationIdentifier = "SYDNEY"
	LocationTelAviv      LocationIdentifier = "TEL_AVIV"
	LocationTokyo        LocationIdentifier = "TOKYO"
	LocationToronto      LocationIdentifier = "TORONTO"
	LocationVancouver    LocationIdentifier = "VANCOUVER"
	LocationVienna       LocationIdentifier = "VIENNA"
	LocationWarsaw       LocationIdentifier = "WARSAW"
	LocationZagreb       LocationIdentifier = "ZAGREB"
	LocationZurich       LocationIdentifier = "ZURICH"
)

type PowerStatus string

const (
	PowerStatusOn      PowerStatus = "ON"
	PowerStatusOff     PowerStatus = "OFF"
	PowerStatusUnknown PowerStatus = "UNKNOWN"
)

type ServerStatusV2 string

const (
	ServerStatusV2Waiting      ServerStatusV2 = "WAITING"
	ServerStatusV2Provisioning ServerStatusV2 = "PROVISIONING"
	ServerStatusV2Maintenance  ServerStatusV2 = "MAINTENANCE"
	ServerStatusV2Unreachable  ServerStatusV2 = "UNREACHABLE"
	ServerStatusV2Active       ServerStatusV2 = "ACTIVE"
)

type IpAddressType string

const (
	IpAddressTypeIPv4 IpAddressType = "IPV4"
	IpAddressTypeIPv6 IpAddressType = "IPV6"
)

type DdosShieldLevel string

const (
	DdosShieldLevelVolumetric DdosShieldLevel = "VOLUMETRIC"
	DdosShieldLevelFull       DdosShieldLevel = "FULL"
	DdosShieldLevelOff        DdosShieldLevel = "OFF"
)

type StorageType string

const (
	StorageTypeSATASSD StorageType = "SATA_SSD"
	StorageTypeHDD     StorageType = "HDD"
	StorageTypeNVMe    StorageType = "NVME"
	StorageTypeSATADOM StorageType = "SATADOM"
	StorageTypeEMMC    StorageType = "EMMC"
)

type StorageInputType string

const (
	StorageInputTypeHDD     StorageInputType = "HDD"
	StorageInputTypeSATASSD StorageInputType = "SATA_SSD"
	StorageInputTypeNVMe    StorageInputType = "NVME"
)

type Raid string

const (
	RaidOther  Raid = "OTHER"
	RaidNone   Raid = "NONE"
	RaidCustom Raid = "CUSTOM"
	Raid0      Raid = "RAID_0"
	Raid1      Raid = "RAID_1"
	Raid5      Raid = "RAID_5"
	Raid6      Raid = "RAID_6"
	Raid10     Raid = "RAID_10"
)

type TrafficPlanType string

const (
	TrafficPlanTypeP95           TrafficPlanType = "P95"
	TrafficPlanTypeMetered       TrafficPlanType = "METERED"
	TrafficPlanTypePeakUnmetered TrafficPlanType = "PEAK_UNMETERED"
	TrafficPlanTypePeakMetered   TrafficPlanType = "PEAK_METERED"
)

type TrafficPlanScope string

const (
	TrafficPlanScopePooled TrafficPlanScope = "POOLED"
	TrafficPlanScopeServer TrafficPlanScope = "SERVER"
)

type PaymentStatus string

const (
	PaymentStatusPaid    PaymentStatus = "PAID"
	PaymentStatusNotPaid PaymentStatus = "NOT_PAID"
	PaymentStatusPastDue PaymentStatus = "PAST_DUE"
)

type PaymentMethod string

const (
	PaymentMethodBankTransfer PaymentMethod = "BANK_TRANSFER"
	PaymentMethodCard         PaymentMethod = "CARD"
	PaymentMethodDPBalance    PaymentMethod = "DP_BALANCE"
	PaymentMethodPayPal       PaymentMethod = "PAYPAL"
	PaymentMethodCreditNote   PaymentMethod = "CREDIT_NOTE"
)

type InvoiceItemType string

const (
	InvoiceItemTypeServer         InvoiceItemType = "SERVER"
	InvoiceItemTypeIP             InvoiceItemType = "IP"
	InvoiceItemTypeFee            InvoiceItemType = "FEE"
	InvoiceItemTypeDiscount       InvoiceItemType = "DISCOUNT"
	InvoiceItemTypeDDoS           InvoiceItemType = "DDOS"
	InvoiceItemTypeBGP            InvoiceItemType = "BGP"
	InvoiceItemTypeCredit         InvoiceItemType = "CREDIT"
	InvoiceItemTypeTraffic        InvoiceItemType = "TRAFFIC"
	InvoiceItemTypeTrafficOverage InvoiceItemType = "TRAFFIC_OVERAGE"
	InvoiceItemTypeOther          InvoiceItemType = "OTHER"
)

type InvoiceType string

const (
	InvoiceTypeDraft InvoiceType = "DRAFT"
	InvoiceTypeTax   InvoiceType = "TAX"
)

type ServerLinksConfigurationStatus string

const (
	ServerLinksConfigurationStatusPending    ServerLinksConfigurationStatus = "PENDING"
	ServerLinksConfigurationStatusInProgress ServerLinksConfigurationStatus = "IN_PROGRESS"
	ServerLinksConfigurationStatusSuccess    ServerLinksConfigurationStatus = "SUCCESS"
	ServerLinksConfigurationStatusFailed     ServerLinksConfigurationStatus = "FAILED"
)

type SupportRequestStatus string

const (
	SupportRequestStatusOpen   SupportRequestStatus = "OPEN"
	SupportRequestStatusClosed SupportRequestStatus = "CLOSED"
)

type SupportRequestCategory string

const (
	SupportRequestCategoryNew            SupportRequestCategory = "NEW"
	SupportRequestCategorySalesInquiry   SupportRequestCategory = "SALES_INQUIRY"
	SupportRequestCategoryNetworkIssue   SupportRequestCategory = "NETWORK_ISSUE"
	SupportRequestCategoryTechnicalIssue SupportRequestCategory = "TECHNICAL_ISSUE"
	SupportRequestCategoryAbuseReport    SupportRequestCategory = "ABUSE_REPORT"
)

type SupportRequestPostBy string

const (
	SupportRequestPostByUser  SupportRequestPostBy = "USER"
	SupportRequestPostByStaff SupportRequestPostBy = "STAFF"
)

type DefaultTrafficPlanType string

const (
	DefaultTrafficPlanTypeP95           DefaultTrafficPlanType = "P95"
	DefaultTrafficPlanTypePeakUnmetered DefaultTrafficPlanType = "PEAK_UNMETERED"
)

type ProvisioningBillingPeriod string

const (
	ProvisioningBillingPeriodDaily   ProvisioningBillingPeriod = "DAILY"
	ProvisioningBillingPeriodMonthly ProvisioningBillingPeriod = "MONTHLY"
)

type PowerAction string

const (
	PowerActionOn    PowerAction = "ON"
	PowerActionOff   PowerAction = "OFF"
	PowerActionReset PowerAction = "RESET"
	PowerActionSoft  PowerAction = "SOFT"
	PowerActionCycle PowerAction = "CYCLE"
)

type BootDevice string

const (
	BootDeviceDisk       BootDevice = "DISK"
	BootDevicePXE        BootDevice = "PXE"
	BootDeviceSafeMode   BootDevice = "SAFE_MODE"
	BootDeviceDiagnostic BootDevice = "DIAGNOSTIC"
	BootDeviceBIOS       BootDevice = "BIOS"
)

type SupportRequestSubject string

const (
	SupportRequestSubjectHardwareIssue       SupportRequestSubject = "HARDWARE_ISSUE"
	SupportRequestSubjectHardwareOther       SupportRequestSubject = "HARDWARE_OTHER"
	SupportRequestSubjectNetworkRouting      SupportRequestSubject = "NETWORK_ROUTING"
	SupportRequestSubjectNetworkBGP          SupportRequestSubject = "NETWORK_BGP"
	SupportRequestSubjectNetworkAdditionalIPs SupportRequestSubject = "NETWORK_ADDITIONAL_IPS"
	SupportRequestSubjectNetworkOther        SupportRequestSubject = "NETWORK_OTHER"
	SupportRequestSubjectSalesServerOrder    SupportRequestSubject = "SALES_SERVER_ORDER"
	SupportRequestSubjectSalesPricing        SupportRequestSubject = "SALES_PRICING"
	SupportRequestSubjectSalesBandwidthPlan  SupportRequestSubject = "SALES_BANDWIDTH_PLAN"
	SupportRequestSubjectSalesOther          SupportRequestSubject = "SALES_OTHER"
	SupportRequestSubjectSalesCancellation   SupportRequestSubject = "SALES_CANCELLATION"
	SupportRequestSubjectSalesServerUpgrade  SupportRequestSubject = "SALES_SERVER_UPGRADE"
)

type SupportRequestPriority string

const (
	SupportRequestPriorityNormal SupportRequestPriority = "NORMAL"
	SupportRequestPriorityHigh   SupportRequestPriority = "HIGH"
	SupportRequestPriorityUrgent SupportRequestPriority = "URGENT"
)

// Output types

type Account struct {
	Name      *string   `json:"name"`
	Email     string    `json:"email"`
	Hostname  *string   `json:"hostname"`
	CreatedAt time.Time `json:"createdAt"`
}

type Location struct {
	Name       string             `json:"name"`
	Region     Region             `json:"region"`
	Short      string             `json:"short"`
	Identifier LocationIdentifier `json:"identifier"`
}

type BillingCycle struct {
	Unit     BillingIntervalUnit `json:"unit"`
	Quantity int                 `json:"quantity"`
	Start    int                 `json:"start"`
}

type SubscriptionItemDetail struct {
	Server      *Server      `json:"server,omitempty"`
	TrafficPlan *TrafficPlan `json:"trafficPlan,omitempty"`
}

type SubscriptionItem struct {
	Description            *string                `json:"description"`
	Price                  float64                `json:"price"`
	Currency               Currency               `json:"currency"`
	Type                   SubscriptionItemType   `json:"type"`
	SubscriptionItemDetail SubscriptionItemDetail `json:"subscriptionItemDetail"`
}

type Subscription struct {
	Name              string             `json:"name"`
	Type              SubscriptionType   `json:"type"`
	Subtotal          float64            `json:"subtotal"`
	Currency          Currency           `json:"currency"`
	BillingCycle      *BillingCycle      `json:"billingCycle,omitempty"`
	CreatedAt         time.Time          `json:"createdAt"`
	SubscriptionItems []SubscriptionItem `json:"subscriptionItems"`
	Invoices          []Invoice          `json:"invoices"`
}

type Period struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

type Payment struct {
	Status PaymentStatus  `json:"status"`
	PaidOn *time.Time     `json:"paidOn,omitempty"`
	Method *PaymentMethod `json:"method,omitempty"`
}

type InvoiceItem struct {
	Description string           `json:"description"`
	Quantity    float64          `json:"quantity"`
	UnitPrice   float64          `json:"unitPrice"`
	Amount      float64          `json:"amount"`
	VatPercent  float64          `json:"vatPercent"`
	Currency    Currency         `json:"currency"`
	Type        *InvoiceItemType `json:"type,omitempty"`
}

type Invoice struct {
	InvoiceNumber string        `json:"invoiceNumber"`
	Subscription  *Subscription `json:"subscription,omitempty"`
	Period        Period        `json:"period"`
	Payment       *Payment      `json:"payment,omitempty"`
	InvoiceItems  []InvoiceItem `json:"invoiceItems"`
	Subtotal      float64       `json:"subtotal"`
	Total         float64       `json:"total"`
	TotalVat      float64       `json:"totalVat"`
	Currency      Currency      `json:"currency"`
	CreatedAt     time.Time     `json:"createdAt"`
	DueDate       time.Time     `json:"dueDate"`
	InvoiceType   *InvoiceType  `json:"invoiceType,omitempty"`
}

type IpAddress struct {
	IsPrimary   bool          `json:"isPrimary"`
	IsBgpPrefix bool          `json:"isBgpPrefix"`
	Type        IpAddressType `json:"type"`
	NetMask     *string       `json:"netMask,omitempty"`
	Gateway     *string       `json:"gateway,omitempty"`
	Network     *string       `json:"network,omitempty"`
	Broadcast   *string       `json:"broadcast,omitempty"`
	IP          string        `json:"ip"`
	CIDR        string        `json:"cidr"`
}

type Ipmi struct {
	IP       *string `json:"ip,omitempty"`
	Username *string `json:"username,omitempty"`
}

type Network struct {
	IpAddresses        []IpAddress     `json:"ipAddresses"`
	DdosShieldLevel    DdosShieldLevel `json:"ddosShieldLevel"`
	Ipmi               Ipmi            `json:"ipmi"`
	HasBgp             *bool           `json:"hasBgp,omitempty"`
	UplinkCapacity     int             `json:"uplinkCapacity"`
	HasLinkAggregation bool            `json:"hasLinkAggregation"`
}

type Cpu struct {
	Name    string `json:"name"`
	Cores   int    `json:"cores"`
	Threads int    `json:"threads"`
}

type Storage struct {
	Size int         `json:"size"`
	Type StorageType `json:"type"`
}

type Ram struct {
	Size int `json:"size"`
}

type Hardware struct {
	Cpus    []Cpu     `json:"cpus"`
	Storage []Storage `json:"storage"`
	Rams    []Ram     `json:"rams"`
}

type OperatingSystem struct {
	OsImageID string `json:"osImageId"`
	Name      string `json:"name"`
}

type System struct {
	Raid            Raid            `json:"raid"`
	OperatingSystem OperatingSystem `json:"operatingSystem"`
}

type TrafficPlan struct {
	Name      string           `json:"name"`
	Type      TrafficPlanType  `json:"type"`
	Scope     TrafficPlanScope `json:"scope"`
	Bandwidth *float64         `json:"bandwidth,omitempty"`
}

type ServerTag struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Billing struct {
	SubscriptionItem SubscriptionItem `json:"subscriptionItem"`
}

type Server struct {
	Name        string         `json:"name"`
	Alias       *string        `json:"alias,omitempty"`
	Hostname    *string        `json:"hostname,omitempty"`
	Location    Location       `json:"location"`
	Uptime      int            `json:"uptime"`
	PowerStatus PowerStatus    `json:"powerStatus"`
	StatusV2    ServerStatusV2 `json:"statusV2"`
	Network     Network        `json:"network"`
	Hardware    Hardware       `json:"hardware"`
	System      System         `json:"system"`
	TrafficPlan TrafficPlan    `json:"trafficPlan"`
	Tags        []ServerTag    `json:"tags"`
	Billing     Billing        `json:"billing"`
}

type ServerLinksConfigurationTask struct {
	TaskID string                         `json:"taskId"`
	Status ServerLinksConfigurationStatus `json:"status"`
}

type PostInstallScript struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
	Content        string    `json:"content"`
	IsAutoSelected bool      `json:"isAutoSelected"`
}

type Gpu struct {
	Name   string `json:"name"`
	Memory int    `json:"memory"`
}

type Port struct {
	Capacity float64 `json:"capacity"`
}

type Uplink struct {
	Ports []Port `json:"ports"`
}

type Money struct {
	Amount   Decimal  `json:"amount"`
	Currency Currency `json:"currency"`
}

type ProvisioningConfiguration struct {
	ConfigurationID   string    `json:"configurationId"`
	Memory            int       `json:"memory"`
	Storage           []Storage `json:"storage"`
	Cpus              []Cpu     `json:"cpus"`
	CpuBenchmarkScore *int      `json:"cpuBenchmarkScore,omitempty"`
	Gpus              []Gpu     `json:"gpus"`
	Uplink            Uplink    `json:"uplink"`
	MonthlyHwPrice    Money     `json:"monthlyHwPrice"`
	DailyHwPrice      Money     `json:"dailyHwPrice"`
	Location          Location  `json:"location"`
	StockCount        int       `json:"stockCount"`
}

type ReverseDnsRecordResponse struct {
	IP       IpAddress `json:"ip"`
	Hostname *string   `json:"hostname,omitempty"`
}

type Post struct {
	ID        int                  `json:"id"`
	Contents  string               `json:"contents"`
	CreatedAt time.Time            `json:"createdAt"`
	Email     string               `json:"email"`
	FullName  string               `json:"fullName"`
	PostBy    SupportRequestPostBy `json:"postBy"`
}

type SupportRequest struct {
	ID              int                     `json:"id"`
	Subject         string                  `json:"subject"`
	Status          SupportRequestStatus    `json:"status"`
	CreatedAt       time.Time               `json:"createdAt"`
	UpdatedAt       time.Time               `json:"updatedAt"`
	NumberOfReplies int                     `json:"numberOfReplies"`
	LastReplyAt     time.Time               `json:"lastReplyAt"`
	FullName        string                  `json:"fullName"`
	Email           string                  `json:"email"`
	Category        *SupportRequestCategory `json:"category,omitempty"`
	Posts           []Post                  `json:"posts,omitempty"`
}

type TrafficStatistics struct {
	Average float64 `json:"average"`
	Last    float64 `json:"last"`
	P95     float64 `json:"p95"`
	Sum     float64 `json:"sum"`
	Maximum float64 `json:"maximum"`
}

type AggregatedTraffic struct {
	StatisticsIn  *TrafficStatistics `json:"statisticsIn,omitempty"`
	StatisticsOut *TrafficStatistics `json:"statisticsOut,omitempty"`
}

type PerServerTraffic struct {
	Server  Server            `json:"server"`
	Traffic AggregatedTraffic `json:"traffic"`
}

type Traffic struct {
	Aggregated AggregatedTraffic  `json:"aggregated"`
	PerServer  []PerServerTraffic `json:"perServer"`
}

type PaginatedInvoiceResponse struct {
	EntriesTotalCount int       `json:"entriesTotalCount"`
	PageCount         int       `json:"pageCount"`
	CurrentPageIndex  int       `json:"currentPageIndex"`
	PageSize          int       `json:"pageSize"`
	NextPageIndex     *int      `json:"nextPageIndex,omitempty"`
	PreviousPageIndex *int      `json:"previousPageIndex,omitempty"`
	IsLastPage        bool      `json:"isLastPage"`
	IsFirstPage       bool      `json:"isFirstPage"`
	Entries           []Invoice `json:"entries"`
}

type PaginatedServerResponse struct {
	EntriesTotalCount int      `json:"entriesTotalCount"`
	PageCount         int      `json:"pageCount"`
	CurrentPageIndex  int      `json:"currentPageIndex"`
	PageSize          int      `json:"pageSize"`
	NextPageIndex     *int     `json:"nextPageIndex,omitempty"`
	PreviousPageIndex *int     `json:"previousPageIndex,omitempty"`
	IsLastPage        bool     `json:"isLastPage"`
	IsFirstPage       bool     `json:"isFirstPage"`
	Entries           []Server `json:"entries"`
}

type PaginatedSubscriptionResponse struct {
	EntriesTotalCount int            `json:"entriesTotalCount"`
	PageCount         int            `json:"pageCount"`
	CurrentPageIndex  int            `json:"currentPageIndex"`
	PageSize          int            `json:"pageSize"`
	NextPageIndex     *int           `json:"nextPageIndex,omitempty"`
	PreviousPageIndex *int           `json:"previousPageIndex,omitempty"`
	IsLastPage        bool           `json:"isLastPage"`
	IsFirstPage       bool           `json:"isFirstPage"`
	Entries           []Subscription `json:"entries"`
}

type PaginatedPostInstallScriptResponse struct {
	EntriesTotalCount int                 `json:"entriesTotalCount"`
	PageCount         int                 `json:"pageCount"`
	CurrentPageIndex  int                 `json:"currentPageIndex"`
	PageSize          int                 `json:"pageSize"`
	NextPageIndex     *int                `json:"nextPageIndex,omitempty"`
	PreviousPageIndex *int                `json:"previousPageIndex,omitempty"`
	IsLastPage        bool                `json:"isLastPage"`
	IsFirstPage       bool                `json:"isFirstPage"`
	Entries           []PostInstallScript `json:"entries"`
}

type ProvisionServerResponse struct {
	Server Server `json:"server"`
}

type SetReverseDnsRecordResponse struct {
	IP IpAddress `json:"ip"`
}

type ChangeServerIpmiPasswordResponse struct {
	Server Server `json:"server"`
}

type PerformServerPowerActionResponse struct {
	Server Server `json:"server"`
}

type SetServerAliasResponse struct {
	Server Server `json:"server"`
}

type SetServerBootDeviceResponse struct {
	Server Server `json:"server"`
}

type SetServerPrimaryIpResponse struct {
	Server Server `json:"server"`
}

// Input types

type InvoiceInput struct {
	InvoiceNumber string `json:"invoiceNumber"`
}

type InvoicesInput struct {
	InvoiceNumberIn []string        `json:"invoiceNumber_in,omitempty"`
	CurrencyIn      []Currency      `json:"currency_in,omitempty"`
	PaymentStatusIn []PaymentStatus `json:"paymentStatus_in,omitempty"`
}

type PaginatedInvoicesInput struct {
	PageIndex int            `json:"pageIndex,omitempty"`
	PageSize  int            `json:"pageSize,omitempty"`
	Filter    *InvoicesInput `json:"filter,omitempty"`
}

type ServerInput struct {
	Name   *string         `json:"name,omitempty"`
	Alias  *string         `json:"alias,omitempty"`
	IP     *string         `json:"ip,omitempty"`
	IpmiIP *string         `json:"ipmiIp,omitempty"`
	Tag    *ServerTagInput `json:"tag,omitempty"`
}

type ServerTagInput struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ServersInput struct {
	NameIn           []string         `json:"name_in,omitempty"`
	AliasIn          []string         `json:"alias_in,omitempty"`
	LocationIn       []string         `json:"location_in,omitempty"`
	RegionIn         []string         `json:"region_in,omitempty"`
	ServerStatusV2In []ServerStatusV2 `json:"serverStatusV2_in,omitempty"`
	PowerStatusIn    []PowerStatus    `json:"powerStatus_in,omitempty"`
	IPIn             []string         `json:"ip_in,omitempty"`
	IpmiIPIn         []string         `json:"ipmiIp_in,omitempty"`
	TagsIn           []ServerTagInput `json:"tags_in,omitempty"`
	TagKey           []string         `json:"tag_key,omitempty"`
	TagValue         []ServerTagInput `json:"tag_value,omitempty"`
}

type PaginatedServersInput struct {
	PageIndex int           `json:"pageIndex,omitempty"`
	PageSize  int           `json:"pageSize,omitempty"`
	Filter    *ServersInput `json:"filter,omitempty"`
}

type SubscriptionInput struct {
	Name string `json:"name"`
}

type SubscriptionsInput struct {
	NameIn     []string           `json:"name_in,omitempty"`
	CurrencyIn []Currency         `json:"currency_in,omitempty"`
	TypeIn     []SubscriptionType `json:"type_in,omitempty"`
}

type PaginatedSubscriptionsInput struct {
	PageIndex int                 `json:"pageIndex,omitempty"`
	PageSize  int                 `json:"pageSize,omitempty"`
	Filter    *SubscriptionsInput `json:"filter,omitempty"`
}

type IntRange struct {
	Min *int `json:"min,omitempty"`
	Max *int `json:"max,omitempty"`
}

type DecimalRange struct {
	Min *Decimal `json:"min,omitempty"`
	Max *Decimal `json:"max,omitempty"`
}

type ProvisioningStorageRequirementInput struct {
	TypeIn    []StorageInputType `json:"type_in,omitempty"`
	TotalSize *IntRange          `json:"totalSize,omitempty"`
	Count     *IntRange          `json:"count,omitempty"`
}

type ProvisioningConfigurationsInput struct {
	CpuNameIn            []string                              `json:"cpuName_in,omitempty"`
	CpuCount             *IntRange                             `json:"cpuCount,omitempty"`
	CpuCores             *IntRange                             `json:"cpuCores,omitempty"`
	CpuThreads           *IntRange                             `json:"cpuThreads,omitempty"`
	CpuBenchmarkScore    *IntRange                             `json:"cpuBenchmarkScore,omitempty"`
	Memory               *IntRange                             `json:"memory,omitempty"`
	GpuCount             *IntRange                             `json:"gpuCount,omitempty"`
	GpuMemory            *IntRange                             `json:"gpuMemory,omitempty"`
	StorageRequirements  []ProvisioningStorageRequirementInput `json:"storageRequirements,omitempty"`
	UplinkTotalCapacity  *IntRange                             `json:"uplinkTotalCapacity,omitempty"`
	MonthlyHwPriceAmount *DecimalRange                         `json:"monthlyHwPriceAmount,omitempty"`
	DailyHwPriceAmount   *DecimalRange                         `json:"dailyHwPriceAmount,omitempty"`
	LocationIdentifierIn []LocationIdentifier                  `json:"locationIdentifier_in,omitempty"`
	RegionIn             []Region                              `json:"region_in,omitempty"`
	StockCount           *IntRange                             `json:"stockCount,omitempty"`
}

type ReverseDnsRecordInput struct {
	IP string `json:"ip"`
}

type ServerLinksConfigurationTaskInput struct {
	TaskID string `json:"taskId"`
}

type PostInstallScriptsInput struct {
	NameIn []string `json:"name_in,omitempty"`
}

type PaginatedPostInstallScriptsInput struct {
	PageIndex int                      `json:"pageIndex,omitempty"`
	PageSize  int                      `json:"pageSize,omitempty"`
	Filter    *PostInstallScriptsInput `json:"filter,omitempty"`
}

type SupportRequestInput struct {
	ID int `json:"id"`
}

type SupportRequestsInput struct {
	Status       *SupportRequestStatus    `json:"status,omitempty"`
	CategoriesIn []SupportRequestCategory `json:"categories_in,omitempty"`
}

type PaginatedSupportRequestsInput struct {
	PageIndex int                   `json:"pageIndex,omitempty"`
	PageSize  int                   `json:"pageSize,omitempty"`
	Filter    *SupportRequestsInput `json:"filter,omitempty"`
}

type TrafficServersInput struct {
	NameIn     []string `json:"name_in,omitempty"`
	AliasIn    []string `json:"alias_in,omitempty"`
	LocationIn []string `json:"location_in,omitempty"`
	RegionIn   []string `json:"region_in,omitempty"`
	IPIn       []string `json:"ip_in,omitempty"`
	IpmiIPIn   []string `json:"ipmiIp_in,omitempty"`
}

type TrafficInput struct {
	From   time.Time            `json:"from"`
	To     time.Time            `json:"to"`
	Filter *TrafficServersInput `json:"filter,omitempty"`
}

// Mutation inputs

type SetDefaultTrafficPlanInput struct {
	Type      DefaultTrafficPlanType `json:"type"`
	Bandwidth float64                `json:"bandwidth"`
}

type ConfigureServerLinksInput struct {
	Server          ServerInput `json:"server"`
	LinkAggregation bool        `json:"linkAggregation"`
}

type CreatePostInstallScriptInput struct {
	Name           string `json:"name"`
	Content        string `json:"content"`
	IsAutoSelected *bool  `json:"isAutoSelected,omitempty"`
}

type UpdatePostInstallScriptInput struct {
	ID             string  `json:"id"`
	Name           *string `json:"name,omitempty"`
	Content        *string `json:"content,omitempty"`
	IsAutoSelected *bool   `json:"isAutoSelected,omitempty"`
}

type DeletePostInstallScriptInput struct {
	ID string `json:"id"`
}

type ProvisionServerInput struct {
	ConfigurationID        string                    `json:"configurationId"`
	BillingPeriod          ProvisioningBillingPeriod `json:"billingPeriod"`
	OsImageID              string                    `json:"osImageId"`
	SSHKeyNames            []string                  `json:"sshKeyNames,omitempty"`
	DisableLinkAggregation *bool                     `json:"disableLinkAggregation,omitempty"`
	PostInstallScriptName  *string                   `json:"postInstallScriptName,omitempty"`
}

type SetReverseDnsRecordInput struct {
	IP       string  `json:"ip"`
	Hostname *string `json:"hostname,omitempty"`
}

type ChangeIpmiPasswordInput struct {
	Server   ServerInput `json:"server"`
	Password string      `json:"password"`
}

type PerformServerPowerActionInput struct {
	Action PowerAction `json:"action"`
	Server ServerInput `json:"server"`
}

type SetServerAliasInput struct {
	Alias  *string     `json:"alias,omitempty"`
	Server ServerInput `json:"server"`
}

type SetServerBootDeviceInput struct {
	BootDevice BootDevice  `json:"bootDevice"`
	Server     ServerInput `json:"server"`
}

type SetServerPrimaryIpInput struct {
	IP     string      `json:"ip"`
	Server ServerInput `json:"server"`
}

type SetServerTagsInput struct {
	Server ServerInput      `json:"server"`
	Tags   []ServerTagInput `json:"tags"`
}

type SetServerTagInput struct {
	Server ServerInput `json:"server"`
	Key    string      `json:"key"`
	Value  *string     `json:"value,omitempty"`
}

type CreateSupportRequestInput struct {
	Message      string                 `json:"message"`
	Subject      SupportRequestSubject  `json:"subject"`
	Priority     SupportRequestPriority `json:"priority"`
	Servers      []string               `json:"servers,omitempty"`
	Sources      []string               `json:"sources,omitempty"`
	Destinations []string               `json:"destinations,omitempty"`
}

type SupportRequestReplyInput struct {
	ID      int    `json:"id"`
	Message string `json:"message"`
}
