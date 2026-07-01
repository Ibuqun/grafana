import { css } from '@emotion/css';
import { useState } from 'react';

import { type IconName, type GrafanaTheme2 } from '@grafana/data';
import { t, Trans } from '@grafana/i18n';
import { Dropdown, Icon, LinkButton, Menu, Stack, Text, useStyles2 } from '@grafana/ui';

interface ExistingItem {
  title: string;
  icon: IconName;
  stats: {
    primary: string;
    secondary: string;
  };
  action: string;
  href: string;
}

const existing: ExistingItem[] = [
  {
    title: 'Kubernetes Monitoring',
    icon: 'kubernetes',
    stats: {
      primary: '3 clusters',
      secondary: '247 pods',
    },
    action: 'Open K8s app',
    href: '#',
  },
  {
    title: 'Hosted Metrics',
    icon: 'chart-line',
    stats: {
      primary: '4.2M series',
      secondary: '12 hosts',
    },
    action: 'Open infrastructure',
    href: '#',
  },
  {
    title: 'Hosted Logs',
    icon: 'file-alt',
    stats: {
      primary: '47 GB ingested',
      secondary: '8 sources',
    },
    action: 'Open Explore (Logs)',
    href: '#',
  },
];

export default function RecommendationExisting() {
  const styles = useStyles2(getStyles);
  const [selected, setSelected] = useState(existing[0]);

  if (!selected) {
    return null;
  }

  return (
    <Stack direction="column" justifyContent="space-between" gap={2} flex={1}>
      <Dropdown
        placement="auto-start"
        overlay={
          <Menu>
            <Menu.Group label={t('home.recommendations.switch', 'Switch to another app you run')}>
              {existing.map((item) => (
                <Menu.Item
                  key={item.title}
                  label={item.title}
                  icon={item.icon}
                  onClick={() => setSelected(item)}
                  active={item === selected}
                />
              ))}
            </Menu.Group>
          </Menu>
        }
      >
        <div className={styles.dropdown}>
          <Stack direction="row" gap={1} alignItems="center">
            <div className={styles.icon}>
              <Icon name={selected.icon} size="lg" />
            </div>

            <Stack direction="column" gap={0}>
              <Text variant="bodySmall" color="secondary">
                <span className={styles.subtitle}>
                  <Trans i18nKey="home.recommendations.existing">Enabled solution</Trans>
                </span>
              </Text>

              <Stack direction="row" gap={0.5} alignItems="center">
                <Text element="h3" variant="h4" color="primary">
                  {selected.title}
                </Text>

                <Icon name="angle-down" className={styles.chevron} />
              </Stack>
            </Stack>
          </Stack>
        </div>
      </Dropdown>

      <Stack direction="column" gap={2}>
        <Stack direction="row" alignItems="baseline" gap={1}>
          <Text variant="h2" color="primary">
            {selected.stats.primary}
          </Text>

          <Text variant="body" color="secondary">
            &middot; {selected.stats.secondary}
          </Text>
        </Stack>
      </Stack>

      <Stack direction="row" alignItems="center" gap={1}>
        <LinkButton
          variant="secondary"
          size="md"
          fill="solid"
          icon="arrow-right"
          iconPlacement="right"
          href={selected.href}
        >
          {selected.action}
        </LinkButton>
      </Stack>
    </Stack>
  );
}

const getStyles = (theme: GrafanaTheme2) => ({
  dropdown: css({
    alignSelf: 'flex-start',
    border: '1px solid transparent',
    borderRadius: theme.shape.radius.default,
    cursor: 'pointer',
    padding: theme.spacing(1),
    margin: theme.spacing(-1),

    '&:hover': {
      background: theme.colors.background.secondary,
      borderColor: theme.colors.border.medium,
    },

    [theme.transitions.handleMotion('no-preference', 'reduce')]: {
      transition: theme.transitions.create(['background-color', 'border-color'], {
        duration: theme.transitions.duration.short,
      }),
    },
  }),
  chevron: css({
    color: theme.colors.text.secondary,

    '[aria-expanded="true"] &': {
      transform: 'rotate(180deg)',
    },
  }),
  icon: css({
    background: theme.colors.background.secondary,
    borderRadius: theme.shape.radius.default,
    border: `1px solid ${theme.colors.border.medium}`,
    color: theme.colors.text.secondary,
    padding: theme.spacing(1.5),
    lineHeight: 0,
  }),
  subtitle: css({
    textTransform: 'uppercase',
    letterSpacing: theme.spacing(0.125),
    opacity: 0.75,
  }),
});
