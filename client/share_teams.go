package client

import (
	"encoding/json"
	"fmt"
)

// ShareTeamsClient provides methods for interacting with Vikunja project team-share endpoints.
type ShareTeamsClient struct {
	c *Client
}

// ShareTeams returns a ShareTeamsClient bound to this Client.
func (c *Client) ShareTeams() *ShareTeamsClient {
	return &ShareTeamsClient{c: c}
}

// List retrieves all teams with access to a project.
// Corresponds to GET /api/v1/projects/{projectID}/teams.
func (st *ShareTeamsClient) List(projectID int64) (json.RawMessage, error) {
	return st.c.Get(fmt.Sprintf("/api/v1/projects/%d/teams", projectID))
}

// Add grants a team access to a project.
// Vikunja uses PUT for addition: PUT /api/v1/projects/{projectID}/teams.
func (st *ShareTeamsClient) Add(projectID int64, body interface{}) (json.RawMessage, error) {
	return st.c.Create(fmt.Sprintf("/api/v1/projects/%d/teams", projectID), body)
}

// Update modifies a team's access rights on a project.
// Vikunja uses POST for updates: POST /api/v1/projects/{projectID}/teams/{teamID}.
func (st *ShareTeamsClient) Update(projectID, teamID int64, body interface{}) (json.RawMessage, error) {
	return st.c.Update(fmt.Sprintf("/api/v1/projects/%d/teams/%d", projectID, teamID), body)
}

// Remove revokes a team's access to a project.
// Corresponds to DELETE /api/v1/projects/{projectID}/teams/{teamID}.
func (st *ShareTeamsClient) Remove(projectID, teamID int64) (json.RawMessage, error) {
	return st.c.Delete(fmt.Sprintf("/api/v1/projects/%d/teams/%d", projectID, teamID))
}
