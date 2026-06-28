import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { PriorityBadge, TagBadge } from './badges'

describe('badges', () => {
  it('renders the priority label', () => {
    render(<PriorityBadge priority="high" />)
    expect(screen.getByText('High')).toBeInTheDocument()
  })

  it('renders the tag text', () => {
    render(<TagBadge tag="Work" />)
    expect(screen.getByText('Work')).toBeInTheDocument()
  })
})
