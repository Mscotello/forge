package linear

// GraphQL queries

const queryViewer = `
query Viewer {
	viewer {
		id
		name
		email
		displayName
		avatarUrl
		active
	}
}
`

const queryTeams = `
query Teams {
	teams {
		nodes {
			id
			name
			key
			description
		}
	}
}
`

const queryTeam = `
query Team($id: ID!) {
	team(id: $id) {
		id
		name
		key
		description
	}
}
`

const queryWorkflowStates = `
query WorkflowStates($teamId: ID!) {
	workflowStates(filter: { team: { id: { eq: $teamId } } }) {
		nodes {
			id
			name
			type
			color
			position
		}
	}
}
`

const queryIssue = `
query Issue($id: ID!) {
	issue(id: $id) {
		id
		identifier
		title
		description
		priority
		url
		sortOrder
		createdAt
		updatedAt
		state {
			id
			name
			type
			color
		}
		assignee {
			id
			name
			email
			displayName
		}
		project {
			id
			name
			description
			state
			url
		}
		team {
			id
			name
			key
		}
	}
}
`

const queryProject = `
query Project($id: ID!) {
	project(id: $id) {
		id
		name
		description
		state
		url
		createdAt
		updatedAt
		startedAt
		targetDate
	}
}
`

const queryProjectIssues = `
query ProjectIssues($projectId: ID!) {
	project(id: $projectId) {
		issues {
			nodes {
				id
				identifier
				title
				description
				priority
				url
				sortOrder
				createdAt
				updatedAt
				state {
					id
					name
					type
					color
				}
				assignee {
					id
					name
					email
					displayName
				}
			}
		}
	}
}
`

// GraphQL mutations

const mutationCreateProject = `
mutation CreateProject($input: ProjectCreateInput!) {
	projectCreate(input: $input) {
		success
		project {
			id
			name
			description
			state
			url
			createdAt
			updatedAt
		}
	}
}
`

const mutationUpdateProject = `
mutation UpdateProject($id: String!, $input: ProjectUpdateInput!) {
	projectUpdate(id: $id, input: $input) {
		success
		project {
			id
			name
			description
			state
			url
			createdAt
			updatedAt
		}
	}
}
`

const mutationCreateIssue = `
mutation CreateIssue($input: IssueCreateInput!) {
	issueCreate(input: $input) {
		success
		issue {
			id
			identifier
			title
			description
			priority
			url
			sortOrder
			createdAt
			updatedAt
			state {
				id
				name
				type
				color
			}
		}
	}
}
`

const mutationUpdateIssue = `
mutation UpdateIssue($id: String!, $input: IssueUpdateInput!) {
	issueUpdate(id: $id, input: $input) {
		success
		issue {
			id
			identifier
			title
			description
			priority
			url
			sortOrder
			createdAt
			updatedAt
			state {
				id
				name
				type
				color
			}
		}
	}
}
`

const mutationCreateAttachment = `
mutation CreateAttachment($input: AttachmentCreateInput!) {
	attachmentCreate(input: $input) {
		success
		attachment {
			id
			title
			url
			subtitle
			createdAt
		}
	}
}
`

const mutationCreateProjectUpdate = `
mutation CreateProjectUpdate($input: ProjectUpdateCreateInput!) {
	projectUpdateCreate(input: $input) {
		success
		projectUpdate {
			id
			body
			health
			createdAt
			updatedAt
		}
	}
}
`
