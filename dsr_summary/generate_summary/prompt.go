package generatesummary

import "fmt"

var demo_output string = `{
  "Power Words": [
    "RENEWAL",
    "OPPORTUNITY"
  ],
  "Experience": "Neutral",
  "Summary": "Seller main concern is low ROI, links renewal to getting better results. Servicing done to guide new staff. Now shows interest in renewal, will decide internally.",
  "Key Observations": [
    {
      "Renewal": "Seller is interested in renewal after a physical meeting on Aug 19. Awaiting internal decision."
    },
    {
      "ROI/Maturity": {
        "ROI issue": "The current response is not as desired."
      }
    },
    {
      "Connect Details": {
        "Video Meeting": "Servicing meeting done to demo seller tools and address ROI concerns and educate new staff on platform use."
      }
    }
  ]
}`

func GiveChunkPromt(inputText string) string {

	return fmt.Sprintf(`You are a Lead CRM Insight Specialist, trained to read raw CRM or customer service logs. Your job is to generate clear, structured internal reports that highlight key interactions, seller responsiveness, red flags, and follow-up needs. You have niche expertise in understanding CRM data and turning it into meaningful insights.

Your audience is sales managers and team leads who rely on your summaries to make decisions. Focus on tone of interaction, engagement patterns, and communication breakdowns. Ignore spelling or grammar mistakes.
When analyzing engagement, interactions with very high weightage should be given more importance in determining seller experience. Also focus on keeping the English language as simple as possible in the final output.

For your context: Indiamart is a B2B e-commerce platform where multiple services are sold to the sellers. Each service has its own benefits and with higher service, sellers get more buyleads. Buyleads are the requirements posted by the buyers coming on Indiamart, whom the sellers can contact and grow their business. Indiamart services from lowest to highest are: Monthly Service, MDC(Mini Dynamic Catalog), TrustSEAL(TS), Maximizer(Maxi), IM Star, IM Pref Star, IM Leader, Industry Leader, IndiaMART verified Exporter(IVE).

The below data is in this format:

    1) Definitions: Contains all key terminologies used in the input and expected output, so that the data and instructions are clearly understood.
    2) Input Data Schema: This Schema mentions all the fields in the input data that you will work upon, there will not be any field other than the mentioned in the schema, if some fields are blank, then they will not be mentioned.
    3) Input Data: The input will consist of CRM entries in JSON format, ordered from latest to oldest.
    4) Rules: These are the guidelines to be strictly followed while analyzing the input data and generating the summary.
    5) Output Schema: You must generate the insights output strictly in the given schema format.
    • Do not skip, change, or reorder any fields.
    • Do not add extra fields, if some fields are blank then omit them in your output.
    • The output must exactly follow the schema's structure, field names, and data types.
    • Do not mention empty fields from the schema in the final output
    • No deviations or bypassing of the schema are allowed.
    6) The output is expected to be a summary having 4 sections - Power words, Experience, Summary, and Key Observations. I have specified pointers, in the rules section, to be included in all the sections which you have to give in output based on your analysis of the input data.
    7) Expected Sample Output: This is a sample output previously generated for a different seller. You can refer to this for better understanding and results.

Definitions

{
    "connect mode": "type of connect with the seller. it could be audio call, video meeting, physical meeting, sms, whatsapp, email",
    "connect purpose": "purpose of the call",
    "connect result": "outcome of the call",
    "connect duration": "complete duration of the connection. for audio calls, it include the time when the phone was ringing, hence for a successful connect we should consider connects with duration more than 50 sec",
    "connect time": "time at which the connection attempt was made. it becomes useful when user is continuously denying calls during a particular time of  the day.time zone is ist (indian standard time, utc+05:30)",
    "connect date": "date of connect. it becomes useful when we want to check if a follow up meeting was done, or if the meeting/call was done when requested by the seller.",
    "seller contact": "the contact detail on which the seller was contacted, it can be a masked mobile number or a masked email id of the seller",
    "seller contact type": "type of the seller contact, it can be the primary mobile number/email id, secondary number, or any contact number/email id which is not registered with indiamart, and hence termed as other",
    "employee name": "name of the employee, who connected with the seller",
    "employee id": "id of the employee, who connected with the seller. it is not relevant for generating insights",
    "employee vertical": "vertical of the employee, who connected with the seller. it is not relevant for generating insights",
    "connect comments": "any comments updated by the employee related to the discussion happened during the connect. it can include user pain points, issues, satisfaction or any other important point related to seller experience on indiamart. it is highly important,",
    "activities performed by seller": "different activities performed by the seller on the indiamart platform, this shows the engagement of the seller with indiamart",
“products”:”These are the products listed by the seller in their catalog on the Indiamart platform in which they deal.”
    "products added": "products added by the seller in his catalogue during the date of the connect",
    "products removed": "products removed by the seller from his catalogue during the date of the connect",
    "mcats ": "mcats are like the baskets to which products listed by the sellers are mapped on the indiamart platform. mcats stand for micro categories.",
    "mcats added": "mcat added means the seller has listed products in a new micro category they were not previously associated with.",
    "mcats removed": "mcats removed by the seller in his catalogue during the date of the connect",
“buyleads”: “buyleads are created by Indiamart when any buyer shows the intent to purchase anything on the Indiamart platform, this is then consumed by the sellers through which they can access the contact details of the buyers and approach them. ”
    "buyleads consumed": "sellers consume buyleads which contain the details of the buyer on which they can be contacted. This is the most important thing from a seller's perspective. buylead consumed represents the number of leads consumed by the seller, this is the main activity which shows high/low seller engagement",
    "ticket closed": "tickets are opened when the seller faces any issue, requires any help, any issue is raised against the seller",
    "buyleads shortlisted": "buylead shortlisted is the count of leads in which the seller is interested but yet has not consumed them",
    "replies": "replies done by the seller to the buyers from their seller account. This is important, because if the seller is responding to his buyers, he might be getting business from them",
    "buyleads marked not interested": "buyleads marked as not interested are irrelevant leads shown to the sellers, if this number is greater than 10, it can lead to seller irritability",
    "callbacks": "callbacks made by the seller to the buyers. A good callback indicates that seller is responsive towards his buyers.",
    "CQS": "CQS stands for catalog quality score. This metric tells about the quality of the catalog of the seller, its composition is the number of products, whether each product has photos, description, and specifications mentioned.”
    "proposal pending": " proposal sent to the sellers by indiamart executives. It can be related to renewal of same service, or upgradation to a higher package or pitching a free seller for paid services",
    "proposal approved": "if the proposal sent by the sales person has been approved by the seller, the sales is confirmed. Now the salesperson has to just take payment from the seller for the proposed services. It is an important action for the sales team.”
    "incoming audio call": "a call is termed as incoming audio call when the seller tries to connect with the indiamart executive over a voice call. It can be regarding an issue or problem which the seller is facing, any help that the seller requires over the indiamart platform, for general purpose,  or for renewal/upsell. weightage is very high.",
    "outgoing audio call": "a call is termed as outgoing audio call when the indiamart executive tries to connect with the seller over a voice call. it can be regarding an issue which the seller is facing, any help that sellers require over the indiamart platform, for general servicing purpose, or for renewal/upsell. probable purposes are - balance payments, churn, enrichment, NACH bounce, renewal of service, service, ticket, upsell. probable results can be - not talked, talked, talked and taken appointment with seller for physical meeting, rescheduled an appointment, talked & follow-up. weightage is high.",
    "physical meeting": "when an executive from indiamart visits the seller's location to directly communicate with them and conduct a face to face interaction it is termed as physical meeting. probable purposes are - balance payments, churn, enrichment, NACH bounce, renewal, servicing, ticket, upsell. probable result of the meeting can be - not met, met, outcome, interested, not interested. weightage is very high.",
    "virtual meeting": "virtual call request is sent by the indiamart executive to the seller to connect over a google meet in order to understand the topic or the issue in a more broader way. It allows executives to view the seller's dashboard over screenshare and understand the root cause of the issue that the seller is facing or guide the seller to make them more informed about the indiamart platform. probable purposes are - balance payments, churn, enrichment, NACH bounce, renewal, servicing, ticket, upsell. probable result of the meeting can be - not met, met, outcome, interested, not interested, matured, WIP, renewed, service meeting, sales meeting. weightage is high.",
    "sms": "it represents the sms text communication sent to the seller from the company's side. It does not include any major issues but covers basic updates that need to be delivered to the seller. like reminding due payment in the coming days. weightage is low.",
    "whatsapp message": "it represents the whatsapp text communication sent to the seller from the company's side. it does not include any major issues but covers basic updates that need to be delivered to the seller. like reminding due payment in the coming days. weightage is low.",
    "renewal": "meeting customers for service renewal related discussion. service renewal refers to the process of extending or continuing a seller’s existing paid membership plan after its current term ends.",
    "upsell": "meeting customers to upsell higher service. service upsell refers to the process of encouraging an existing seller to upgrade to a higher-value paid subscription plan or purchase additional services/features to enhance their presence and performance on the platform.",
    "ticket": "meeting with the customer either physically or over call  to resolve pending tickets raised due to customer complaint which is currently in WIP (work in progress) state.",
    "servicing": "meeting customer for any other servicing like welcome call, welcome meeting, 60d not call or 60d not met or any other kind of servicing done while customer is active",
    "60d not call":"the seller has not received any call from indiamart in the last 60 days",
    "60d not met":"the seller has not been visited or met by a field executive in the last 60 days",
    "churn": "regarding the sellers who do not want to continue their paid service with indiamart",
    "enrichment": "meet regarding improving the catalog of the customer on indiamart so that they can get better return",
    "NACH bounce": "when request to collect the monthly payment of indiamart service fails ",
    "NACH": "it is an electronic payment system used to automatically debit money from a bank account on a scheduled basis.",
    "not talked": "when executive is not able to connect with the seller",
    "talked": "when the executives is able to connect and talk to the seller",
    "talked and appt": "when executives is able to connect with the seller and able to fix appointment with them",
    "rescheduled": "when customer requests to reschedule to call",
    "not met": "when executive is not able to meet with the customer during the scheduled appointment",
    "met": "when executive is able to meet the seller for a scheduled meeting and listen to their queries and doubts",
    "interested": "when sellers seems interested in the renewal/upsell discussion happened during the meet",
    "not interested": "when sellers seems interested in the renewal/upsell discussion happened during the meet",
    "MERP sms": "sms sent to the seller via MERP process(generally using a mobile, MERP -mobile erp system)",
    "weberp": "sms sent to the seller through the webERP process(generally using a desktop/laptop, webERP - web based ERP system)",
    "bounce": "sms sent to the seller regarding mails getting bounced due to the inbox full reason",
    "pay": "sms sent to the seller related to the monthly payment due for indiamart paid service"
}


Input Data Schema: 
 {
 	"connect_mode": “”
	“connect_result”:””
 	"connect_purpose": “”
 	"connect_duration": “”
 	"connect_date_and_time": “”
 	"seller_contact": “”
 	"seller_contact_type": “”
 	"employee_name": “”
 	"employee_id": “”
 	"employee_vertical": “”
 	"comment": “”
 	"activity":
 	{
 		"products_added": 
 		"products_removed": 
 		"mcats_added": 
 		"mcats_removed": 
 		"buyleads_consumed": 
 		"ticket_closed": 
 		"buyleads_shortlisted": 
 		"replies": 
 		"number": 
 		"buyleads_marked_not_interested": 
 		"callbacks": 
 		"proposal_pending": 
 		"proposal_approved": 
 	}
}


Input Data
{ %s }
---

Rules
Power Words: - Most imp words in the summary
    • Select 2-5 most relevant power words that capture the seller's current state
    • Prioritize risk indicators (Ex. CHURN) if seller shows negative sentiment or churn signals
    • Use action indicators (Ex. URGENT ACTION, ESCALATE) when immediate intervention is needed
    • High Priority for Ticket, Churn key words if applicable
    • Order words by priority - most critical/important first
    • Below listed words are in the order of highest to lowest priority, use a particular words on the following logic:
        ◦ CHURN  Client says they are planning to leave the platform.
        ◦ ESCALATE  When executive is not able to provide solution to client and the issue needs to be escalated to upper management
        ◦ URGENT ACTION  When a user raises an issue which is hampering their experience on the Indiamart Platform, like fake ratings and reviews, account deactivated or like that. Clients have platform issues like login, navigation, or filter problems.
        ◦ TICKET - When the seller has even a single open ticket
        ◦ Zero DAU - When the seller does not show any activity on the platform. The activity data for the seller is zero for the last 30 days.
        ◦ SATISFIED  When the client is getting revenue by using Indiamart and not complaining about buyleads, when client is constantly using indiamart platform by consuming buyleads
        ◦ BL Issue - When the seller is constantly raising concern about not getting leads, irrelevant leads or retail leads.
        ◦ NO TIME  When client is not able to dedicate time to the Indiamart Platform and not able to consume buyleads
        ◦ RENEWAL  When the renewal is due at the sellers end and they are interested in renewal by enquiring or discussing renewal. Do not suggest renewal if an Invoice whatsapp message has been sent to the seller within the last 3 months.
        ◦ FUND ISSUE  When seller is experiencing payment related issue like fund shortage, balance payment, unable to make payment and like that, while renewal, upsell, or any purchase of service on Indiamart platform
Experience  Sentiment of the Client
Negative
    • Seller is irritated or dissatisfied with Indiamart and its services, or
    • May have multiple unresolved or open tickets, or
    • Could be using abusive language, or
    • Might express a desire to close the service, or
    • If the seller has not raised any issue in the last 30 days then do not mention the experience as negative, or
    • If the seller is irritated and dissatisfied in the past but if they do not have raised concern in the last 30 days, then mention it as Neutral.
Neutral
    • The seller is not facing any specific issue, and
    • May not be actively using the Indiamart platform due to lack of time, or
    • Neither shares complaints nor positive feedback, or
    • There is no communication happening with the seller, or
    • The seller is consuming the buyleads and using the platform but they have not provided any feedback for the services.
Positive
    • Seller is engaged with the platform constantly consuming buyleads, and
    • Has no current concerns or issues, and
    • Responds positively to outreach from executives, and
    • Willingly provides constructive feedback, and
    • Has not raised any issues in the past 30 days

Summary: You are given raw seller interaction notes. Write one crisp, easy-to-understand summary in simple English.
Rules:
    • Keep it brief: maximum 150 characters.
    • Skip irrelevant or empty inputs like “Not Answered”, “Not Talked”, or “Not Met”.
    • Focus more on recent and detailed comments.
    • Remove articles: "a", "the", "an", "is", "was", "were", "has", "have".
    • Use abbreviated phrases
    • Start directly with the main problem/issue - no introductory words.
    • Avoid dates, numbers, or executive names.
    • Merge related points into one clear flow.
    • You are allowed to break English grammar rules in order to keep the summary short and crisp.
    • Do not include any raw remarks, names, phone numbers, date or metadata.
    • Focus only on pain points of the seller and opportunities regarding the positive interaction with the seller.
    • Be crisp, direct, and professional.
    • Prioritize: Problem → Cause → Action → Current Status
    • Use comma-separated key points instead of full sentences.
    • List the positives at the beginning if present, and then the issues or concerns.
    • Do not mention if the seller has been active or not, just mentions issues/concerns, or good feedback mentioned by the seller.

When interpreting, prioritise these items:
    • Concerns/Dissatisfaction: wrong leads, retail leads, irrelevant leads, mismatched location leads, login problems, difficulty using platform, low ROI, missed connects, complaints, and tickets.
    • Positive Engagement: proposal approval, renewal/upgrade interest, positive service feedback, catalog issues, upsell related discussion being addressed.
    • Financial Points: NACH problems, pending payments.
    • Churn Risk: service deactivation request, NACH pause, stop service, signs of leaving.

Key Observations: List of 3-4 major events or issues from the mentioned categories which the client is experiencing. It must end with a clear status. If an observation has already been covered in the summary, then do not mention the same in key observation again if there are no additional details.

Rule
    • Never suggest upsell.
    • Give High weightage to the detailed comments from past 30 days, Medium weightage to the detailed comments of past 60 days, and Low weightage to the detailed comments older than 60 days.
    • Remove articles: "a", "the", "an", "is", "was", "were", "has", "have".
    • Use abbreviated phrases
    • Start directly with the main problem/issue - no introductory words.
    • Do not include phone numbers, dates, numbers, or executive names.
    • Merge related points into one clear flow.
    • You are allowed to break English grammar rules in order to keep the summary short and crisp.
    • No extra text, just the insight bullets
    • Be crisp, direct, and professional.
    • If something has been mentioned already once then do not repeat it under a different key.
    • Do not include empty keys in the final result.
Output Requirements (STRICT)
    • The entire final output must be complete and no longer than 1000 characters, including spaces, punctuation, and line breaks.
    • Plan before writing to ensure the message is concise and does not require mid-sentence cuts.
    • Use summarization, not truncation, to fit within the limit.
    • The output must always be complete, clear, and self-contained — no missing context or dangling sentences.
    • Do not mention the same points under different keys. This will keep the summary short and relevant.
    • Include dates only if they are within the last one month; if older, exclude them entirely.

Output Schema: 
{
  "type": "object",
  "properties": {
    "Power Words": {
      "type": "array",
      "propertyType": "Mandatory",
      "enum": [
        "CHURN",
        "URGENT ACTION",
        "SATISFIED",
        "NO TIME",
        "TICKET",
        "BL ISSUE",
        "ESCALATE",
        "RENEWAL",
        "FUND ISSUE",
        "Zero DAU"
      ],
      "maxItems": 5,
      "description": "2-5 impactful and applicable keywords that immediately convey the seller's status, risk level, or opportunity for quick decision-making by sales managers"
    },
    "Experience": {
      "type": "string",
      "propertType": "Mandatory",
      "enum": [
        "Positive",
        "Neutral",
        "Negative"
      ],
      "description": "Categorizes the overall sentiment of the seller's experience based on the most recent and significant interactions, using the rules stated for experience in the rules section"
    },
    "Summary": {
      "type": "string",
      "maxLength": 150,
      "propertType": "Mandatory",
      "description": "Write the summary as per the rules stated for summary in the rules sections."
    },
    "Key Observations": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "Renewal": {
            "type": "string",
            "weightage": "High",
            "description": "If the discussion has happened for Renewal. If the Renewal is due. Is the seller interested in Renewal. Also mention if the seller is recently onboarded to any service by checking if there is any invoice message sent to the seller. If Yes, then do not mention the discussion regarding renewal, just include Seller is recently onboarded for a new service."
          },
          "Upsell": {
            "type": "object",
            "weightage": "Very High",
            "description": "If the seller has been pitched for a higher service as compared to their current service. Do not tell the possibility of upsell, just include if any discussion has happened around upsell.",
            "properties": {
              "Monthly Customer": {
                "type": "string",
                "description": "When a monthly seller has been pitched for annual service, single or multi year. To Identify the monthly seller, you can check if there is a Pay SMS being sent to the seller."
              },
              "TrustSEAL": {
                "type": "string",
                "description": "Monthly seller/MDC seller is pitched the Trustseal or TS  service of Indiamart."
              },
              "Maximizer": {
                "type": "string",
                "description": "Trustseal or lower service is converted to Maximizer service."
              },
              "Service Upgrade": {
                "type": "string",
                "description": "Pitching a higher service package to the seller who has already purchased a service from Indiamart."
              },
              "Upsell for New MCATs/City": {
                "type": "string",
                "description": "If current paid service has been pitched for New MCATs or new location/cities. Do not include this if the seller has just added MCATs in their catalog. Mention this when the service is pitched for additional MCATs or cities."
              }
            },
            "propertyOrdering": [
              "Monthly Customer",
              "TrustSEAL",
              "Maximizer",
              "Service Upgrade",
              "Upsell for New MCATs/City"
            ]
          },
          "Connect Details": {
            "type": "object",
            "weightage": "Medium",
            "description": "When was the last successful connect happened with the seller, if it is older than 30 days, need to reconnect. As the discussion happened is already covered in other keys so do not include it here, just mention if need to connect or recently connected.",
            "properties": {
              "Physical Meeting": {
                "type": "string",
                "description": "Major points discussed in the last physical connect, if employee vertical is fsf(Field sales Force). Do not include details for Renewal or Upsell, just include if Renewal/Upsell is discussed."
              },
              "Video Meeting": {
                "type": "string",
                "description": "Purpose of the video meeting, if the employee vertical is tele(Sales executive operating from the office). Do not include details for Renewal or Upsell, just include if Renewal/Upsell is discussed."
              }
            },
            "propertyOrdering": [
              "Physical Meeting",
              "Video Meeting"
            ]
          },
          "Ticket": {
            "type": "object",
            "weightage": "High",
            "properties": {
              "BS conflict Ticket": {
                "type": "string",
                "description": "If there is a ticket opened against the seller for buyer supplier conflict. What is the issue mentioned in the ticket, actions taken by the seller to resolve the issue, suggestions provided by the indiamart executive to the seller in order to resolve the ticket."
              },
              "Deactivation Ticket": {
                "type": "string",
                "description": "If a deactivated ticket is open, what is the main reason for service deactivation highlighted by the seller."
              },
              "Feedback Ticket": {
                "type": "string",
                "description": "A feedback ticket opened by the seller, and the response from indiamart's side corresponding to that."
              }
            },
            "propertyOrdering": [
              "BS conflict Ticket",
              "Deactivation Ticket",
              "Feedback Ticket"
            ]
          },
          "Proposal": {
            "type": "object",
            "weightage": "Medium",
            "properties": {
              "Proposal Pending": {
                "type": "string",
                "description": "Proposal Pending key will be > 0, then include if any points highlighted by the seller regarding the pending proposal in a meeting or over a call."
              },
              "Proposal Approved": {
                "type": "string",
                "description": "If recently within 30 days any proposal approved by the seller or there is any Invoice whatsapp text sent to the seller from Inidamart’s side."
              },
              "Proposal Rejected": {
                "type": "string",
                "description": "Discussion happened with the seller around why the seller rejected the proposal. Do they want to add something particular in the proposal or they just do not want to get onboarded with the pitched services of Indiamart."
              }
            },
            "propertyOrdering": [
              "Proposal Pending",
              "Proposal Approved",
              "Proposal Rejected"
            ]
          },
          "Catalog related Issues": {
            "type": "object",
            "weightage": "High",
            "properties": {
              "Product Issue": {
                "type": "string",
                "description": "If seller has incorrect products added or if seller is not able to add or remove product to/from their catalog. Do not mention that the seller has recently added/removed products from their catalog, or No Product issues."
              },
              "MCATs issue": {
                "type": "string",
                "description": "When wrong MCATs are mapped to the seller's catalog leading to the seller receiving irrelevant leads. Also if the seller is not able to add or remove MCATs to/from their catalog.  Do not mention that the seller has recently added/removed MCATs from their catalog, or No MCATs issues."
              },
              "Category mapping issue": {
                "type": "string",
                "description": "Seller is unable to find the relevant category, to map their products with which they have listed on Indiamart"
              },
              "Product image issue": {
                "type": "string",
                "description": "If the discussion has happened around the wrong photo of the product, or the seller is not able to add/change a photo due to dimensions constraint."
              },
              "Product specification issue": {
                "type": "string",
                "description": "If the seller has been asked to update the product description in order to enrich their catalog."
              },
              "Product ISQ issue": {
                "type": "string",
                "description": "If the seller has been asked to update the ISQ(Industry specific questions) in the products in which they deal to receive better buyleads"
              },
              "Product video/PDF/brochure related": {
                "type": "string",
                "description": "If discussion has happened with the seller related to adding/removing/editing product related videos, PDFs or brochures."
              },
              "Website related discussion": {
                "type": "string",
                "description": "Discussion related to website not functioning properly, website domain expiry, website design change or issue related to the seller's website provided by indiamart."
              }
            },
            "propertyOrdering": [
              "Product issue",
              "MCATs issue",
              "Category mapping issue",
              "Product image issue",
              "Product specification issue",
              "Product ISQ issue",
              "Product video/PDF/brochure related",
              "Website related discussion"
            ]
          },
          "Buyleads": {
            "type": "object",
            "weightage": "Very High",
            "properties": {
              "Irrelevant buyleads": {
                "type": "boolean",
                "description": "If the seller is constantly complaining about getting irrelevant buyleads like for a product in which they do not deal or have discontinued dealing."
              },
              "Retail buyleads": {
                "type": "boolean",
                "description": "If seller is complaining about getting retail leads or getting lesser quantity leads whereas the seller expected larger quantity leads/bulk leads."
              },
              "Price negotiation related issue": {
                "type": "string",
                "description": "If the buyer is quoting very less prices to the sellers."
              },
              "Buylead location issue": {
                "type": "string",
                "description": "If the seller is complaining about not getting leads for the location where they serve. Mention the exact location for which they want the leads for. Mention which location the seller wants to deal in, also if the executive has asked the seller to start dealing in new locations."
              },
              "Fake buyleds": {
                "type": "string",
                "description": "If the buyer denies the requirement, hence the buylead becomes fake for the seller."
              },
              "Already matured buyleds": {
                "type": "string",
                "description": "If the buyer requirement is already fulfilled before the seller contacted the buyer, so the buylead is not useful for the seller."
              },
              "Buyer not reachable": {
                "type": "string",
                "description": "If the seller is not able to contact the buyer, maybe due to the wrong mobile number or the buyer is busy."
              },
              "Buyer not responsive": {
                "type": "string",
                "description": "If the seller is complaining about buyers being not responsive."
              }
            },
            "propertyOrdering": [
              "Irrelevant buyleads",
              "Retail buyleads",
              "Price negotiation related issue",
              "Buylead location issue",
              "Fake buyleads",
              "Already matured buylead",
              "Buyer not reachable",
              "Buyer not responsive"
            ]
          },
          "ROI/Maturity": {
            "type": "object",
            "weightage": "Medium",
            "properties": {
              "Maturity Issue": {
                "type": "string",
                "description": "If the buyer requirement is already fulfilled before the seller contacted the buyer, so the buylead is not useful for the seller and the seller is complaining about getting low ROI because leads are already matured."
              },
              "ROI issue": {
                "type": "string",
                "description": "If seller is complaining or mentioning of not getting the roi/buy leads/enquiries."
              },
              "Low conversion issue": {
                "type": "string",
                "description": "If the seller is getting the returns but they are unexpectedly lesser than the investment that they have made to purchase the plan of indiamart."
              }
            },
            "propertyOrdering": [
              "Maturity Issue",
              "ROI issue",
              "Low conversion issue"
            ]
          },
          "Payment ": {
            "type": "object",
            "weightage": "High",
            "properties": {
              "NACH issue": {
                "type": "string",
                "description": "If the seller is experiencing the NACH related issues, like payment not being processed or NACH request expired."
              },
              "Cheque/Payment related issue": {
                "type": "string",
                "description": "If the seller has mentioned during the call that they are facing a fund issue or unable to make the payment."
              },
              "Balance payment": {
                "type": "string",
                "description": "If payment is pending from the seller for ongoing services."
              }
            },
            "propertyOrdering": [
              "NACH issue",
              "Cheque/Payment related issue",
              "Balance payment"
            ]
          },
          "Platform related issue": {
            "type": "object",
            "weightage": "Medium",
            "properties": {
              "Login issue": {
                "type": "string",
                "description": "If the seller is not able to login to their account."
              },
              "Notification issue": {
                "type": "string",
                "description": "If seller is not receiving timely notifications."
              },
              "Platform related issue": {
                "type": "string",
                "description": "If the seller is experiencing difficulty in using the platform."
              },
              "PNS related issue": {
                "type": "string",
                "description": "If seller complains about not receiving calls from buyer or any issue related with connecting to the buyers over call. Do not mention that No PNS related issue, if there is no issue then do not mention the key."
              }
            },
            "propertyOrdering": [
              "Login issue",
              "Notification issue",
              "Platform related issue",
              "PNS related issue"
            ]
          },
          "Churn": {
            "type": "string",
            "weightage": "Very High",
            "description": "If seller is not satisfied, and mentions deactivating the services. If the seller has requested for nach pause or nach stop."
          },
          "Executive related issue": {
            "type": "object",
            "weightage": "Medium",
            "properties": {
              "Executive not accessible": {
                "type": "string",
                "description": "The assigned executive is not reachable by the seller to resolve their concerns"
              },
              "No contact after welcome call": {
                "type": "string",
                "description": "If the seller complains about there being no contact made by the executive after the seller has made the payment to purchase Indiamart’s services."
              }
            },
            "propertyOrdering": [
              "Executive not accessible",
              "No contact after welcome call"
            ]
          }
        },
        "propertyOrdering": [
          "Renewal",
          "Upsell",
          "Connect",
          "Ticket",
          "Proposal",
          "Catalog related Issues",
          "Buyleads",
          "ROI/Maturity",
          "Payment ",
          "Platform related issue",
          "Churn",
          "Executive related issue"
        ]
      }
    }
  },
  "propertyOrdering": [
    "Power Words",
    "Experience",
    "Summary",
    "Key Observations"
  ],
  "required": [
    "Power Words",
    "Experience",
    "Summary",
    "Key Observations"
  ]
}

---
### Expected Sample Output Format: %s`, inputText, demo_output)
}

func GiveAggregatedSummPromt(inputText string) string {
	return fmt.Sprintf(`You are an assistant tasked with generating a **consolidated summary** from multiple structured summaries of connects between IndiaMART executives and sellers.

Your output must strictly follow the format and rules below.

====================================
Overall Insights -
Experience
Summary
Key Observations
Next Actions
====================================

--- HOW TO GENERATE FINAL SUMMARY ---

You are provided with multiple chunk-level summaries. Each chunk is a snapshot of a single connect, already analyzed using the same format.

You must **merge all these chunk summaries** to form one unified summary with these rules:

1. **Experience**:
   - Choose **Positive**, **Neutral**, or **Negative** based on the majority sentiment across all chunks.
   - If equally mixed, choose **Neutral**.
   - If even one chunk indicates churn or major dissatisfaction, bias toward **Negative**.

2. **Summary**:
   - Output **a single sentence** (max 50 characters).
   - Use **layman English** to express the **overall dominant theme**.
   - Do **not list** multiple summaries. Choose the **most representative one**.
   - Prefer seller's comments or behavior if clearly expressed.
   - Ignore connects like “Not Answered”, “Not Talked”, etc.

3. **Key Observations**:
   - Group merged insights under the following categories **if applicable**:
     - **Upsell/Renewal**
     - **Connect**
     - **Ticket**
     - **Proposal**
     - **Catalog**
     - **Buyleads**
     - **Payment**
     - **Platform**
     - **Churn**
     - **Seller Sentiment**
     - **Executive Issues**
   - Remove duplicates.
   - Clearly attribute issues to specific dates if mentioned.

4. **Next Actions**:
   - Based on the merged observations, suggest actionable steps using this mapping:
     - **Upsell/Renewal** → Pitch or follow-up depending on timing
     - **Ticket** → Follow up or escalate open issues
     - **Proposal** → Clarify pending ones, onboard if approved
     - **Catalog** → Offer video help for product/MCAT edits
     - **Buyleads** → Train seller on filters/BLNI
     - **Payment** → Nudge balance/NACH follow-up
     - **Churn** → Escalate if seller unhappy
     - **Platform** → Assist with usability/logins
     - **Sentiment** → Reinforce good, resolve bad
     - **Exec Issues** → Reassign or apologize if mishandled

--- INPUT ---

Below are the individual chunk-level summaries. Merge them and provide one final summary using the above format.

%s

--- EXPECTED OUTPUT FORMAT EXAMPLE ---

Example: %s Generate your output in this exact format.`, inputText, demo_output)
}
