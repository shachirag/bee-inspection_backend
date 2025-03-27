package revenueCat
 
import (
    "time"
)
 
type SmsNotificationReqDto struct {
    IsActive bool      `json:"isActive"`
    Expiry   time.Time `json:"expiry"`
}
 
type RevenueCatWebhookPayloadResDto struct {
    Status  bool   `json:"status"`
    Message string `json:"message"`
}
 
type RevenueCatWebhookReqPayload struct {
    Event struct {
        EventTimestampMs         int64    `json:"event_timestamp_ms" bson:"event_timestamp_ms"`
        ProductID                string   `json:"product_id" bson:"product_id"`
        PeriodType               string   `json:"period_type" bson:"period_type"`
        PurchasedAtMs            int64    `json:"purchased_at_ms" bson:"purchased_at_ms"`
        ExpirationAtMs           int64    `json:"expiration_at_ms" bson:"expiration_at_ms"`
        Environment              string   `json:"environment" bson:"environment"`
        EntitlementID            string   `json:"entitlement_id" bson:"entitlement_id"`
        EntitlementIDs           []string `json:"entitlement_ids" bson:"entitlement_ids"`
        PresentedOfferingID      string   `json:"presented_offering_id" bson:"presented_offering_id"`
        TransactionID            string   `json:"transaction_id" bson:"transaction_id"`
        OriginalTransactionID    string   `json:"original_transaction_id" bson:"original_transaction_id"`
        IsFamilyShare            bool     `json:"is_family_share" bson:"is_family_share"`
        CountryCode              string   `json:"country_code" bson:"country_code"`
        AppUserID                string   `json:"app_user_id" bson:"app_user_id"`
        Aliases                  []string `json:"aliases" bson:"aliases"`
        OriginalAppUserID        string   `json:"original_app_user_id" bson:"original_app_user_id"`
        Currency                 string   `json:"currency" bson:"currency"`
        Price                    float64  `json:"price" bson:"price"`
        PriceInPurchasedCurrency float64  `json:"price_in_purchased_currency" bson:"price_in_purchased_currency"`
        SubscriberAttributes     struct {
            Email struct {
                UpdatedAtMs int64  `json:"updated_at_ms" bson:"updated_at_ms"`
                Value       string `json:"value" bson:"value"`
            } `json:"$email" bson:"$email"`
        } `json:"subscriber_attributes" bson:"subscriber_attributes"`
        Store              string  `json:"store" bson:"store"`
        TakehomePercentage float64 `json:"takehome_percentage" bson:"takehome_percentage"`
        OfferCode          string  `json:"offer_code" bson:"offer_code"`
        Type               string  `json:"type" bson:"type"`
        ID                 string  `json:"id" bson:"id"`
        AppID              string  `json:"app_id" bson:"app_id"`
    } `json:"event" bson:"event"`
    APIVersion string `json:"api_version" bson:"api_version"`
}
 
type RevenueCatWebhookPayload struct {
    // OriginalTransactionID    string    `json:"original_transaction_id" bson:"original_transaction_id"`
    // TransactionID            string    `json:"transaction_id" bson:"transaction_id"`
    Type                     string    `json:"type" bson:"type"`
    // ExpirationAtMilliseconds int64     `json:"expiration_at_ms" bson:"expiration_at_ms"`
    PurchasedAtMilliseconds  int64     `json:"purchased_at_ms" bson:"purchased_at_ms"`
    // EntitlementID            string    `json:"entitlement_id" bson:"entitlement_id"`
    // EntitlementIDs           []string `json:"entitlement_ids" bson:"entitlement_ids"`
    OriginalAppUserID        string    `json:"original_app_user_id" bson:"original_app_user_id"`
    AppUserID                string    `json:"app_user_id" bson:"app_user_id"`
    Currency                 string    `json:"currency" bson:"currency"`
    Price                    float64   `json:"price" bson:"price"`
    // PriceInPurchasedCurrency float64   `json:"price_in_purchased_currency" bson:"price_in_purchased_currency"`
    // Store                    string    `json:"store" bson:"store"`
    // ID                       string    `json:"id" bson:"id"`
    // AppID                    string    `json:"app_id" bson:"app_id"`
    // CreatedAt                time.Time `json:"createdAt" bson:"createdAt"`
    // UpdatedAt                time.Time `json:"updatedAt" bson:"updatedAt"`
}