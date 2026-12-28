Feature: Looking up ISO 3166-1 country codes (https://www.iso.org/iso-3166-country-codes.html)

  Scenario Outline: A country is found by any of its codes
    When I look up the <key> "<value>"
    Then the country is "United Kingdom of Great Britain and Northern Ireland"

    Examples:
      | key     | value                                                |
      | alpha-2 | GB                                                   |
      | alpha-3 | GBR                                                  |
      | numeric | 826                                                  |
      | name    | United Kingdom of Great Britain and Northern Ireland |

  Scenario: An unknown code finds nothing
    When I look up the alpha-2 "??"
    Then no country is found

  Scenario: A name prefix matches regardless of case
    When I search for names starting "united states"
    Then the matches are:
      | United States Minor Outlying Islands |
      | United States of America             |
