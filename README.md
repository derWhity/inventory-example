# Inventory Example

This project is a simple example of an inventory system handling computers of a company and their assigned employees.

## Assumptions

Based on the requirements stated in the project description, I made the following assumptions and decisions:

- **The text`arbitrary database` means "database of choice"** \
  For this reason I opted for a SQLite database since it is the most lightweight and easy-to-use for such an example 
  project. Since I'm most familiar with sqlX, I opted for that instead of an ORM like GORM. \ 
  If the `arbitrary database` was meant to mean "database-agnostic", I would have opted for GORM instead.
  <br/><br/>
- **No requirement for storing the employee/user** \
  Normally, an employee record would also be stored alongside the computer record. The requirements document only states
  that the computer record should hold an optional employee abbreviation. Due to a computer only being assigned to one
  employee at a time, this abbreviation is enough for storing a 1:n relationship between the two. For this case study,
  leaving out the employee record is fine. A full-fledged system would have a separate employee table and use the
  employee's ID to link it to the computer. \
  \
  The following additional assumptions were made for the employee abbreviation:
  - For the sake of not needing to handle `null/nil` fields, the application assumes that a computer with an empty string
  in the employee abbreviation is not assigned.
  - Employee abbreviations are treated as case-insensitive and will be normalized to lowercase letters when storing. \
    This reduces unwanted duplicates when using the abbreviation as identifier for an employee.
  <br/><br/>
- **No requirements for authentication and authorization** \
  Due to the nature of this case study, I omitted any authentication and authorization logic.
  Normally, it would be implemented based on the company or product standards. This mighe be done as logic in the load 
  balancer in front of this application, as a separate microservice(s) or based on OIDC or OAuth with token validation 
  inside the application.
  <br/><br/>
- **No knowledge about the developer's environment** \
  To have a consistent development environment, I opted for a dev container setup as well as docker-compose-based build 
  and execution.
  <br/><br/>
- **Configurability** \
  Since the overhead is minimal, I opted for a Viper-based configuration setup. This way, either a config file, 
  environment variables or command line flags can be used to configure the application.
  <br/><br/>
- **Structured logging** \
  For simplified monitoring, I opted for structured logging by default. Since there is no requirement for a specific
  logging format, I used properties I deemed useful.
  <br/><br/>
- **GoKit-style layered setup** \
  I opted for splitting the application into "transport", "service" and "repository" layers - each based on interfaces.
  This makes it easier to switch-out layers for testing and allows for easier extension in the future 
  (e.g., switching to a different database or using a different transport layer like gRPC)
  <br/><br/>
- **Gin** \
  I opted for Gin for this implementation since I'm most familiar with it at this point in time. Also, request validation
  is built-in, which makes the implementation less boilerplate-heavy. \
  GoKit would be too much overhead for this case study. Other options like Echo or native Go HTTP handlers could be
  used as well.
  <br/><br/>
- **No separation between database model and transferred schema** \
  The same struct is being used for both the database model and the JSON representation in the REST API to simplify the 
  implementation for now. \
  Normally, based on client requirements, these models should be kept separate in order to have more control over what
  is passed to the client and in which format.
  <br/><br/>

## Missing parts for production-readiness

- **Authentication and authorization** \
  As mentioned above, based on the architecture of the whole system, access to the application should be restricted to
  authorized users. Also, access to individual entities might be restricted to certain roles as well.
  <br/><br/>
- **Instrumentation for monitoring and tracing** \
  Normally, production-ready applications should be easy to monitor with tools like Prometheus so that (Dev)Ops is able
  to get a comprehensive view of the application's health and performance. Also, the instrumentation of traces like
  OpenTracing or OpenTelemetry should be done so that there is a clear view of the application's execution flow. 
  Especially for a distributed system, for which the existence of a notification microservice is a strong hint for, this
  is a best practice.
  <br/><br/>
- **CI/CD** \
  The docker-based approach for this case study might not fit the requirements of the final system. So the project
  needs to be adapted to the CI/CD system of choice.
  <br/><br/>
- **Additional middlewares** \
  Depending on further system requirements, rate limiting the access to the API might be necessary.
  This can be done on the application level or by using a load balancer in front of the application.
  Also, CSRF protection might be a viable option.
  <br/><br/>
- **OpenAPI specs** \
  An OpenAPI specification should be written or generated for the application. Based on the chosen approach, also 
  auto-generating the transport layer code might be an option.
  <br/><br/>
- **Refactoring** \
  I assumed a project structure based on my experiences while not going too overboard with complexity.
  Based on the coding standards of the company, the project might need to be adapted. \
  In addition, the API might also require some refactoring:
  - A `PATCH /api/computer/{id}` might make sense for updating only a subset of properties.
    This would make the separate employee assignment endpoint obsolete.
  - A healthcheck endpoint might also make sense, since it can be instrumentalized inside an OCI image to report
    back the container's health status to the container engine.
    <br/><br/>
- **Testing** \
  Additional unit- and integration tests should be added for the project to have a full test-suite.
  The current implementation only implements a subset of tests. These tests are either explanatory for other tests to
  implement or are the result of sections in the code developed via TDD (e.g, `macAddress_test.go`)
  <br/><br/>
- **Pagination** \
  For the sake of simplicity, pagination was omitted in the `ListComputers` endpoint. For larger datasets, it makes 
  sense to add it, though.
  <br/><br/>
- **Adding entities** \
  As mentioned above, it might make sense to create an `Employee` model to store more than the abbreviation.
  Other entities might also be needed based on further requirements.
- **Remove shortcuts in error handling** \
  Most errors are handled in the most simple way available. In order to have a more resilient software, 