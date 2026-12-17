#  Stocky

- It is a platform which reward users with shares of stocks from NSE/BSE.
- To get the reward user need to do some activities like - User onboarding, referrals, trading milestone
- Once user gets the reward then stocky needs to purchase the stocks from NSE/BSE and bear all associated transaction cost too.
- So reward = shares 

## Functional Reqs
- user should get full quantity of rewarded shares.(nse/bse full stocks)
- sys needs to support fractional share.
- stocky is responsible for purchasing rewarded shares.
- every reward transaction must be recorded.
- stocky is even responsible for extra deductions/taxes and all, user should not be able to see it.
- we need to fetch the stock prices too for nse/bse.(every hour)


## APIs - need to build
1. POST /reward - record that user has been rewarded with X shares of a stock at a given timestamp(utc most probab).
2. GET /today-stocks/{userID} - Return all stock rewards for the user for today.
3. GET /historical-inr/{userID} – Return the INR value of the user’s stock rewards for all past days (up to yesterday).
4. GET /stats/{userID} - total shares rewarded today (grouped by stock symbol), current inr value of the entire portfolio(value that got accumulated - througout the life time of a user via rewards).
5. BONUS (not compulsion) GET /portfolio/{userID} : show holdings per stock symbol with current INR value.

> Use gin for routing and logrus for logging