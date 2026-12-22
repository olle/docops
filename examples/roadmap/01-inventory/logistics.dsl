workspace "Logistics Platform" "Initial inventory view of order entry and customer service bounded contexts." {
    !identifiers hierarchical

    properties {
        "docops.version" "c4/0.1"
        "docops.id" "docops:c4://examples/roadmap/01-inventory/logistics.dsl"
    }

    model {
        customer = person "Customer" "Places orders and asks about order status." {
            properties {
                "docops.id" "customer"
            }
        }

        serviceAgent = person "Customer Service Agent" "Handles customer questions and order issues." {
            properties {
                "docops.id" "service-agent"
            }
        }

        logisticsPlatform = softwareSystem "Logistics Platform" "Accepts and tracks customer orders." {
            properties {
                "docops.id" "logistics-platform"
            }

            orderEntryApi = container "Order Entry API" "Accepts new orders and exposes order status." "OpenAPI 3.1" {
                properties {
                    "docops.id" "order-entry-api"
                }
            }

            orderEvents = container "Order Events" "Publishes order lifecycle events for downstream consumers." "AsyncAPI 3.0" {
                properties {
                    "docops.id" "order-events"
                }
            }

            customerServiceApi = container "Customer Service API" "Provides customer records for service agents." "OpenAPI 3.1" {
                properties {
                    "docops.id" "customer-service-api"
                }
            }
        }

        customer -> logisticsPlatform.orderEntryApi "Places orders" "HTTPS/JSON"
        serviceAgent -> logisticsPlatform.customerServiceApi "Looks up customers" "HTTPS/JSON"
        logisticsPlatform.orderEntryApi -> logisticsPlatform.orderEvents "Publishes order lifecycle events" "messaging"
        logisticsPlatform.customerServiceApi -> logisticsPlatform.orderEvents "Consumes order events for customer context" "messaging"
    }

    views {
        systemContext logisticsPlatform "SystemContext" "System context for the logistics platform." {
            include *
            autoLayout lr
        }

        container logisticsPlatform "Containers" "Containers of the logistics platform." {
            include *
            autoLayout lr
        }
    }
}
