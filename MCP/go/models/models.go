package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// Company represents the Company schema from the OpenAPI specification
type Company struct {
	Annual_revenue string `json:"annual_revenue,omitempty"` // Annual revenue
	Vat_number string `json:"vat_number,omitempty"` // VAT number
	Read_only bool `json:"read_only,omitempty"`
	Status string `json:"status,omitempty"`
	Custom_fields []CustomField `json:"custom_fields,omitempty"`
	Bank_accounts []BankAccount `json:"bank_accounts,omitempty"`
	Row_type map[string]interface{} `json:"row_type,omitempty"`
	Last_name string `json:"last_name,omitempty"` // The last name of the person.
	Parent_id string `json:"parent_id,omitempty"` // Parent ID
	Sales_tax_number string `json:"sales_tax_number,omitempty"`
	Image string `json:"image,omitempty"`
	Abn_branch string `json:"abn_branch,omitempty"` // An ABN Branch (also known as a GST Branch) is used if part of your business needs to account for GST separately from its parent entity.
	Addresses []Address `json:"addresses,omitempty"`
	Websites []Website `json:"websites,omitempty"`
	Acn string `json:"acn,omitempty"` // The Australian Company Number (ACN) is a nine digit number with the last digit being a check digit calculated using a modified modulus 10 calculation. ASIC has adopted a convention of always printing and displaying the ACN in the format XXX XXX XXX; three blocks of three characters, each block separated by a blank.
	Ownership string `json:"ownership,omitempty"` // Ownership
	Fax string `json:"fax,omitempty"`
	Updated_by string `json:"updated_by,omitempty"`
	Social_links []SocialLink `json:"social_links,omitempty"`
	Payee_number string `json:"payee_number,omitempty"`
	Number_of_employees string `json:"number_of_employees,omitempty"` // Number of employees
	Created_by string `json:"created_by,omitempty"`
	Currency string `json:"currency,omitempty"` // Indicates the associated currency for an amount of money. Values correspond to [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217).
	Description string `json:"description,omitempty"`
	Name string `json:"name"`
	Deleted bool `json:"deleted,omitempty"`
	Interaction_count int `json:"interaction_count,omitempty"`
	First_name string `json:"first_name,omitempty"` // The first name of the person.
	Id string `json:"id,omitempty"`
	Updated_at string `json:"updated_at,omitempty"`
	Salutation string `json:"salutation,omitempty"` // A formal salutation for the person. For example, 'Mr', 'Mrs'
	Birthday string `json:"birthday,omitempty"` // The date of birth of the person.
	Last_activity_at string `json:"last_activity_at,omitempty"`
	Phone_numbers []PhoneNumber `json:"phone_numbers,omitempty"`
	Abn_or_tfn string `json:"abn_or_tfn,omitempty"` // An ABN is necessary for operating a business, while a TFN (Tax File Number) is required for any person working in Australia.
	Industry string `json:"industry,omitempty"` // Industry
	Emails []Email `json:"emails,omitempty"`
	Created_at string `json:"created_at,omitempty"`
	Owner_id string `json:"owner_id,omitempty"`
	Tags []string `json:"tags,omitempty"`
}

// PaymentRequiredResponse represents the PaymentRequiredResponse schema from the OpenAPI specification
type PaymentRequiredResponse struct {
	Detail string `json:"detail,omitempty"` // Contains parameter or domain specific information related to the error and why it occurred.
	ErrorField string `json:"error,omitempty"` // Contains an explanation of the status_code as defined in HTTP/1.1 standard (RFC 7231)
	Message string `json:"message,omitempty"` // A human-readable message providing more details about the error.
	Ref string `json:"ref,omitempty"` // Link to documentation of error type
	Status_code float64 `json:"status_code,omitempty"` // HTTP status code
	Type_name string `json:"type_name,omitempty"` // The type of error returned
}

// BankAccount represents the BankAccount schema from the OpenAPI specification
type BankAccount struct {
	Bic string `json:"bic,omitempty"`
	Account_type string `json:"account_type,omitempty"` // The type of bank account.
	Bsb_number string `json:"bsb_number,omitempty"` // A BSB is a 6 digit numeric code used for identifying the branch of an Australian or New Zealand bank or financial institution.
	Account_number string `json:"account_number,omitempty"` // A bank account number is a number that is tied to your bank account. If you have several bank accounts, such as personal, joint, business (and so on), each account will have a different account number.
	Branch_identifier string `json:"branch_identifier,omitempty"` // A branch identifier is a unique identifier for a branch of a bank or financial institution.
	Currency string `json:"currency,omitempty"` // Indicates the associated currency for an amount of money. Values correspond to [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217).
	Account_name string `json:"account_name,omitempty"` // The name which you used in opening your bank account.
	Iban string `json:"iban,omitempty"`
	Bank_code string `json:"bank_code,omitempty"` // A bank code is a code assigned by a central bank, a bank supervisory body or a Bankers Association in a country to all its licensed member banks or financial institutions.
}

// GetCustomerSupportCustomerResponse represents the GetCustomerSupportCustomerResponse schema from the OpenAPI specification
type GetCustomerSupportCustomerResponse struct {
	Operation string `json:"operation"` // Operation performed
	Resource string `json:"resource"` // Unified API resource name
	Service string `json:"service"` // Apideck ID of service provider
	Status string `json:"status"` // HTTP Response Status
	Status_code int `json:"status_code"` // HTTP Response Status Code
	Data CustomerSupportCustomer `json:"data"`
}

// UnexpectedErrorResponse represents the UnexpectedErrorResponse schema from the OpenAPI specification
type UnexpectedErrorResponse struct {
	Status_code float64 `json:"status_code,omitempty"` // HTTP status code
	Type_name string `json:"type_name,omitempty"` // The type of error returned
	Detail interface{} `json:"detail,omitempty"` // Contains parameter or domain specific information related to the error and why it occurred.
	ErrorField string `json:"error,omitempty"` // Contains an explanation of the status_code as defined in HTTP/1.1 standard (RFC 7231)
	Message string `json:"message,omitempty"` // A human-readable message providing more details about the error.
	Ref string `json:"ref,omitempty"` // Link to documentation of error type
}

// CreateCustomerSupportCustomerResponse represents the CreateCustomerSupportCustomerResponse schema from the OpenAPI specification
type CreateCustomerSupportCustomerResponse struct {
	Service string `json:"service"` // Apideck ID of service provider
	Status string `json:"status"` // HTTP Response Status
	Status_code int `json:"status_code"` // HTTP Response Status Code
	Data UnifiedId `json:"data"`
	Operation string `json:"operation"` // Operation performed
	Resource string `json:"resource"` // Unified API resource name
}

// UnprocessableResponse represents the UnprocessableResponse schema from the OpenAPI specification
type UnprocessableResponse struct {
	ErrorField string `json:"error,omitempty"` // Contains an explanation of the status_code as defined in HTTP/1.1 standard (RFC 7231)
	Message string `json:"message,omitempty"` // A human-readable message providing more details about the error.
	Ref string `json:"ref,omitempty"` // Link to documentation of error type
	Status_code float64 `json:"status_code,omitempty"` // HTTP status code
	Type_name string `json:"type_name,omitempty"` // The type of error returned
	Detail string `json:"detail,omitempty"` // Contains parameter or domain specific information related to the error and why it occurred.
}

// SocialLink represents the SocialLink schema from the OpenAPI specification
type SocialLink struct {
	Id string `json:"id,omitempty"`
	TypeField string `json:"type,omitempty"`
	Url string `json:"url"`
}

// Opportunity represents the Opportunity schema from the OpenAPI specification
type Opportunity struct {
	Priority string `json:"priority,omitempty"` // The priority level of the opportunity.
	Id string `json:"id,omitempty"` // A unique identifier for the opportunity.
	Date_stage_changed string `json:"date_stage_changed,omitempty"` // The date and time when the stage of the opportunity was last changed.
	Lead_id string `json:"lead_id,omitempty"` // The unique identifier of the lead associated with the opportunity.
	Pipeline_id string `json:"pipeline_id,omitempty"` // The unique identifier of the pipeline associated with the opportunity
	Last_activity_at string `json:"last_activity_at,omitempty"` // The date and time of the last activity associated with the opportunity.
	Description string `json:"description,omitempty"` // A description of the opportunity.
	Currency string `json:"currency,omitempty"` // Indicates the associated currency for an amount of money. Values correspond to [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217).
	Updated_by string `json:"updated_by,omitempty"` // The unique identifier of the user who last updated the opportunity.
	Win_probability float64 `json:"win_probability,omitempty"` // The probability of winning the opportunity, expressed as a percentage.
	Created_by string `json:"created_by,omitempty"` // The unique identifier of the user who created the opportunity.
	Custom_fields []CustomField `json:"custom_fields,omitempty"`
	Primary_contact_id string `json:"primary_contact_id"` // The unique identifier of the primary contact associated with the opportunity.
	Won_reason_id string `json:"won_reason_id,omitempty"` // The unique identifier of the reason why the opportunity was won.
	Date_lead_created string `json:"date_lead_created,omitempty"` // The date and time when the lead associated with the opportunity was created.
	Deleted bool `json:"deleted,omitempty"` // Indicates whether the opportunity has been deleted.
	Pipeline_stage_id string `json:"pipeline_stage_id,omitempty"` // The unique identifier of the stage in the pipeline associated with the opportunity.
	Close_date string `json:"close_date,omitempty"` // The actual closing date for the opportunity. If close_date is null, the opportunity is not closed yet.
	Title string `json:"title"` // The title or name of the opportunity.
	Company_id string `json:"company_id,omitempty"` // The unique identifier of the company associated with the opportunity.
	Date_last_contacted string `json:"date_last_contacted,omitempty"` // The date and time when the opportunity was last contacted.
	Expected_revenue float64 `json:"expected_revenue,omitempty"` // The expected revenue from the opportunity
	Created_at string `json:"created_at,omitempty"` // The date and time when the opportunity was created.
	Loss_reason string `json:"loss_reason,omitempty"` // The reason why the opportunity was lost.
	Updated_at string `json:"updated_at,omitempty"` // The date and time when the opportunity was last updated.
	Contact_ids []string `json:"contact_ids,omitempty"` // An array of unique identifiers of all contacts associated with the opportunity.
	Lead_source string `json:"lead_source,omitempty"` // The source of the lead associated with the opportunity.
	Owner_id string `json:"owner_id,omitempty"` // The unique identifier of the user who owns the opportunity.
	Status string `json:"status,omitempty"` // The current status of the opportunity.
	Monetary_amount float64 `json:"monetary_amount,omitempty"` // The monetary value associated with the opportunity
	Status_id string `json:"status_id,omitempty"` // The unique identifier of the current status of the opportunity.
	Loss_reason_id string `json:"loss_reason_id,omitempty"` // The unique identifier of the reason why the opportunity was lost.
	Company_name string `json:"company_name,omitempty"` // The name of the company associated with the opportunity.
	TypeField string `json:"type,omitempty"` // The type of the opportunity
	Contact_id string `json:"contact_id,omitempty"` // The unique identifier of the contact associated with the opportunity.
	Interaction_count float64 `json:"interaction_count,omitempty"` // The number of interactions with the opportunity.
	Stage_last_changed_at string `json:"stage_last_changed_at,omitempty"` // The date and time when the stage of the opportunity was last changed.
	Tags []string `json:"tags,omitempty"`
	Source_id string `json:"source_id,omitempty"` // The unique identifier of the source of the opportunity.
	Won_reason string `json:"won_reason,omitempty"` // The reason why the opportunity was won.
}

// Website represents the Website schema from the OpenAPI specification
type Website struct {
	Id string `json:"id,omitempty"`
	TypeField string `json:"type,omitempty"`
	Url string `json:"url"`
}

// Contact represents the Contact schema from the OpenAPI specification
type Contact struct {
	Fax string `json:"fax,omitempty"`
	Owner_id string `json:"owner_id,omitempty"`
	Suffix string `json:"suffix,omitempty"`
	Title string `json:"title,omitempty"`
	Company_name string `json:"company_name,omitempty"`
	Email_domain string `json:"email_domain,omitempty"`
	First_email_at string `json:"first_email_at,omitempty"`
	Gender string `json:"gender,omitempty"`
	Websites []Website `json:"websites,omitempty"`
	First_name string `json:"first_name,omitempty"`
	Active bool `json:"active,omitempty"`
	Updated_at string `json:"updated_at,omitempty"`
	Tags []string `json:"tags,omitempty"`
	Addresses []Address `json:"addresses,omitempty"`
	Company_id string `json:"company_id,omitempty"`
	Created_at string `json:"created_at,omitempty"`
	Custom_fields []CustomField `json:"custom_fields,omitempty"`
	Image string `json:"image,omitempty"`
	Last_name string `json:"last_name,omitempty"`
	TypeField string `json:"type,omitempty"`
	Middle_name string `json:"middle_name,omitempty"`
	Id string `json:"id,omitempty"`
	Photo_url string `json:"photo_url,omitempty"` // The URL of the photo of a person.
	Prefix string `json:"prefix,omitempty"`
	Last_activity_at string `json:"last_activity_at,omitempty"`
	Name string `json:"name"`
	Lead_id string `json:"lead_id,omitempty"`
	Lead_source string `json:"lead_source,omitempty"`
	Current_balance float64 `json:"current_balance,omitempty"`
	First_call_at string `json:"first_call_at,omitempty"`
	Phone_numbers []PhoneNumber `json:"phone_numbers,omitempty"`
	Emails []Email `json:"emails,omitempty"`
	Birthday string `json:"birthday,omitempty"`
	Social_links []SocialLink `json:"social_links,omitempty"`
	Department string `json:"department,omitempty"`
	Description string `json:"description,omitempty"`
	Language string `json:"language,omitempty"` // language code according to ISO 639-1. For the United States - EN
	Status string `json:"status,omitempty"`
}

// TooManyRequestsResponse represents the TooManyRequestsResponse schema from the OpenAPI specification
type TooManyRequestsResponse struct {
	Status_code float64 `json:"status_code,omitempty"` // HTTP status code
	Type_name string `json:"type_name,omitempty"` // The type of error returned
	Detail map[string]interface{} `json:"detail,omitempty"`
	ErrorField string `json:"error,omitempty"` // Contains an explanation of the status_code as defined in HTTP/1.1 standard (RFC 6585)
	Message string `json:"message,omitempty"` // A human-readable message providing more details about the error.
	Ref string `json:"ref,omitempty"` // Link to documentation of error type
}

// BadRequestResponse represents the BadRequestResponse schema from the OpenAPI specification
type BadRequestResponse struct {
	ErrorField string `json:"error,omitempty"` // Contains an explanation of the status_code as defined in HTTP/1.1 standard (RFC 7231)
	Message string `json:"message,omitempty"` // A human-readable message providing more details about the error.
	Ref string `json:"ref,omitempty"` // Link to documentation of error type
	Status_code float64 `json:"status_code,omitempty"` // HTTP status code
	Type_name string `json:"type_name,omitempty"` // The type of error returned
	Detail interface{} `json:"detail,omitempty"` // Contains parameter or domain specific information related to the error and why it occurred.
}

// CustomerSupportCustomer represents the CustomerSupportCustomer schema from the OpenAPI specification
type CustomerSupportCustomer struct {
	Phone_numbers []PhoneNumber `json:"phone_numbers,omitempty"`
	Addresses []Address `json:"addresses,omitempty"`
	Id string `json:"id,omitempty"` // A unique identifier for an object.
	Updated_by string `json:"updated_by,omitempty"` // The user who last updated the object.
	Created_at string `json:"created_at,omitempty"` // The date and time when the object was created.
	Emails []Email `json:"emails,omitempty"`
	Tax_number string `json:"tax_number,omitempty"`
	Updated_at string `json:"updated_at,omitempty"` // The date and time when the object was last updated.
	Created_by string `json:"created_by,omitempty"` // The user who created the object.
	Notes string `json:"notes,omitempty"`
	Status string `json:"status,omitempty"` // Customer status
	Last_name string `json:"last_name,omitempty"` // The last name of the person.
	Bank_accounts BankAccount `json:"bank_accounts,omitempty"`
	Company_name string `json:"company_name,omitempty"` // The name of the company.
	Currency string `json:"currency,omitempty"` // Indicates the associated currency for an amount of money. Values correspond to [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217).
	First_name string `json:"first_name,omitempty"` // The first name of the person.
	Individual bool `json:"individual,omitempty"`
}

// CustomField represents the CustomField schema from the OpenAPI specification
type CustomField struct {
	Description string `json:"description,omitempty"` // More information about the custom field
	Id string `json:"id"`
	Name string `json:"name,omitempty"` // Name of the custom field.
	Value string `json:"value,omitempty"`
}

// NotFoundResponse represents the NotFoundResponse schema from the OpenAPI specification
type NotFoundResponse struct {
	Type_name string `json:"type_name,omitempty"` // The type of error returned
	Detail interface{} `json:"detail,omitempty"` // Contains parameter or domain specific information related to the error and why it occurred.
	ErrorField string `json:"error,omitempty"` // Contains an explanation of the status_code as defined in HTTP/1.1 standard (RFC 7231)
	Message string `json:"message,omitempty"` // A human-readable message providing more details about the error.
	Ref string `json:"ref,omitempty"` // Link to documentation of error type
	Status_code float64 `json:"status_code,omitempty"` // HTTP status code
}

// DeleteCustomerSupportCustomerResponse represents the DeleteCustomerSupportCustomerResponse schema from the OpenAPI specification
type DeleteCustomerSupportCustomerResponse struct {
	Operation string `json:"operation"` // Operation performed
	Resource string `json:"resource"` // Unified API resource name
	Service string `json:"service"` // Apideck ID of service provider
	Status string `json:"status"` // HTTP Response Status
	Status_code int `json:"status_code"` // HTTP Response Status Code
	Data UnifiedId `json:"data"`
}

// Lead represents the Lead schema from the OpenAPI specification
type Lead struct {
	Custom_fields []CustomField `json:"custom_fields,omitempty"`
	Social_links []SocialLink `json:"social_links,omitempty"`
	Name string `json:"name"`
	Addresses []Address `json:"addresses,omitempty"`
	Description string `json:"description,omitempty"`
	Monetary_amount float64 `json:"monetary_amount,omitempty"`
	Title string `json:"title,omitempty"`
	Fax string `json:"fax,omitempty"`
	Emails []Email `json:"emails,omitempty"`
	Id string `json:"id,omitempty"`
	Status string `json:"status,omitempty"`
	Websites []Website `json:"websites,omitempty"`
	Tags []string `json:"tags,omitempty"`
	Updated_at string `json:"updated_at,omitempty"`
	Company_id string `json:"company_id,omitempty"`
	Contact_id string `json:"contact_id,omitempty"`
	Created_at string `json:"created_at,omitempty"`
	Last_name string `json:"last_name,omitempty"`
	Phone_numbers []PhoneNumber `json:"phone_numbers,omitempty"`
	Language string `json:"language,omitempty"` // language code according to ISO 639-1. For the United States - EN
	Currency string `json:"currency,omitempty"` // Indicates the associated currency for an amount of money. Values correspond to [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217).
	First_name string `json:"first_name,omitempty"`
	Owner_id string `json:"owner_id,omitempty"`
	Prefix string `json:"prefix,omitempty"`
	Lead_source string `json:"lead_source,omitempty"`
	Company_name string `json:"company_name"`
}

// Email represents the Email schema from the OpenAPI specification
type Email struct {
	TypeField string `json:"type,omitempty"`
	Email string `json:"email"`
	Id string `json:"id,omitempty"`
}

// UnifiedId represents the UnifiedId schema from the OpenAPI specification
type UnifiedId struct {
	Id string `json:"id"` // The unique identifier of the resource
}

// NotImplementedResponse represents the NotImplementedResponse schema from the OpenAPI specification
type NotImplementedResponse struct {
	Status_code float64 `json:"status_code,omitempty"` // HTTP status code
	Type_name string `json:"type_name,omitempty"` // The type of error returned
	Detail interface{} `json:"detail,omitempty"` // Contains parameter or domain specific information related to the error and why it occurred.
	ErrorField string `json:"error,omitempty"` // Contains an explanation of the status_code as defined in HTTP/1.1 standard (RFC 7231)
	Message string `json:"message,omitempty"` // A human-readable message providing more details about the error.
	Ref string `json:"ref,omitempty"` // Link to documentation of error type
}

// UnauthorizedResponse represents the UnauthorizedResponse schema from the OpenAPI specification
type UnauthorizedResponse struct {
	Status_code float64 `json:"status_code,omitempty"` // HTTP status code
	Type_name string `json:"type_name,omitempty"` // The type of error returned
	Detail string `json:"detail,omitempty"` // Contains parameter or domain specific information related to the error and why it occurred.
	ErrorField string `json:"error,omitempty"` // Contains an explanation of the status_code as defined in HTTP/1.1 standard (RFC 7231)
	Message string `json:"message,omitempty"` // A human-readable message providing more details about the error.
	Ref string `json:"ref,omitempty"` // Link to documentation of error type
}

// Links represents the Links schema from the OpenAPI specification
type Links struct {
	Current string `json:"current,omitempty"` // Link to navigate to the current page through the API
	Next string `json:"next,omitempty"` // Link to navigate to the previous page through the API
	Previous string `json:"previous,omitempty"` // Link to navigate to the previous page through the API
}

// PhoneNumber represents the PhoneNumber schema from the OpenAPI specification
type PhoneNumber struct {
	TypeField string `json:"type,omitempty"`
	Area_code string `json:"area_code,omitempty"`
	Country_code string `json:"country_code,omitempty"`
	Extension string `json:"extension,omitempty"`
	Id string `json:"id,omitempty"`
	Number string `json:"number"`
}

// Address represents the Address schema from the OpenAPI specification
type Address struct {
	City string `json:"city,omitempty"` // Name of city.
	County string `json:"county,omitempty"` // Address field that holds a sublocality, such as a county
	Line4 string `json:"line4,omitempty"` // Line 4 of the address
	Longitude string `json:"longitude,omitempty"`
	Street_number string `json:"street_number,omitempty"` // Street number
	Contact_name string `json:"contact_name,omitempty"`
	Fax string `json:"fax,omitempty"`
	Latitude string `json:"latitude,omitempty"`
	Line2 string `json:"line2,omitempty"` // Line 2 of the address
	Salutation string `json:"salutation,omitempty"`
	Country string `json:"country,omitempty"` // country code according to ISO 3166-1 alpha-2.
	Website string `json:"website,omitempty"`
	Name string `json:"name,omitempty"`
	Line3 string `json:"line3,omitempty"` // Line 3 of the address
	TypeField string `json:"type,omitempty"`
	Postal_code string `json:"postal_code,omitempty"` // Zip code or equivalent.
	Id string `json:"id,omitempty"`
	Line1 string `json:"line1,omitempty"` // Line 1 of the address e.g. number, street, suite, apt #, etc.
	State string `json:"state,omitempty"` // Name of state
	Row_version string `json:"row_version,omitempty"` // A binary value used to detect updates to a object and prevent data conflicts. It is incremented each time an update is made to the object.
	Email string `json:"email,omitempty"`
	StringField string `json:"string,omitempty"`
	Phone_number string `json:"phone_number,omitempty"`
}

// Meta represents the Meta schema from the OpenAPI specification
type Meta struct {
	Cursors map[string]interface{} `json:"cursors,omitempty"` // Cursors to navigate to previous or next pages through the API
	Items_on_page int `json:"items_on_page,omitempty"` // Number of items returned in the data property of the response
}

// UpdateCustomerSupportCustomerResponse represents the UpdateCustomerSupportCustomerResponse schema from the OpenAPI specification
type UpdateCustomerSupportCustomerResponse struct {
	Data UnifiedId `json:"data"`
	Operation string `json:"operation"` // Operation performed
	Resource string `json:"resource"` // Unified API resource name
	Service string `json:"service"` // Apideck ID of service provider
	Status string `json:"status"` // HTTP Response Status
	Status_code int `json:"status_code"` // HTTP Response Status Code
}

// GetCustomerSupportCustomersResponse represents the GetCustomerSupportCustomersResponse schema from the OpenAPI specification
type GetCustomerSupportCustomersResponse struct {
	Meta Meta `json:"meta,omitempty"` // Response metadata
	Operation string `json:"operation"` // Operation performed
	Resource string `json:"resource"` // Unified API resource name
	Service string `json:"service"` // Apideck ID of service provider
	Status string `json:"status"` // HTTP Response Status
	Status_code int `json:"status_code"` // HTTP Response Status Code
	Data []CustomerSupportCustomer `json:"data"`
	Links Links `json:"links,omitempty"` // Links to navigate to previous or next pages through the API
}
