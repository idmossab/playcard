erDiagram
    CARDS ||--|{ CHILDREN : "has 1 or 2"
    CARDS ||--o{ SESSIONS : "opens"
    CARDS ||--o{ TRANSACTIONS : "has"
    SESSIONS ||--|{ SESSION_KIDS : "includes"
    CHILDREN ||--o{ SESSION_KIDS : "joins"
    DEVICES ||--o{ TRANSACTIONS : "records"
    USERS ||--o{ TRANSACTIONS : "makes"

    USERS {
        int id PK
        string username
        string password_hash
        string role
    }
    CARDS {
        int id PK
        string uid
        int number
        int type
        string status
        string parent_name
        string parent_phone
        datetime created_at
    }
    CHILDREN {
        int id PK
        int card_id FK
        string name
    }
    DEVICES {
        int id PK
        string name
        string kind
        int price
        string api_key
        int active
    }
    SESSIONS {
        int id PK
        int card_id FK
        string package
        string status
        datetime started_at
        datetime ends_at
    }
    SESSION_KIDS {
        int session_id FK
        int child_id FK
        string state
    }
    TRANSACTIONS {
        int id PK
        int card_id FK
        int points
        int money_mad
        string type
        int device_id FK
        int user_id FK
        string request_id
        datetime created_at
    }
    SETTINGS {
        string key PK
        string value
    }