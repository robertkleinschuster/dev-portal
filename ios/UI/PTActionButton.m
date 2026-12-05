#import "PTActionButton.h"
#import "PTTheme.h"

@implementation PTActionButton {
    BOOL _large;
}

+ (instancetype)buttonLarge:(BOOL)large {
    PTActionButton *b = [self buttonWithType:UIButtonTypeSystem];
    b->_large = large;
    b.translatesAutoresizingMaskIntoConstraints = NO;
    [b setContentHuggingPriority:UILayoutPriorityRequired forAxis:UILayoutConstraintAxisHorizontal];
    [b setContentCompressionResistancePriority:UILayoutPriorityRequired forAxis:UILayoutConstraintAxisHorizontal];
    [b showState:PTInstallUnknown];
    return b;
}

- (void)showTitle:(NSString *)title prominent:(BOOL)prominent {
    UIButtonConfiguration *c = prominent ? [UIButtonConfiguration filledButtonConfiguration] : [UIButtonConfiguration grayButtonConfiguration];
    c.cornerStyle = UIButtonConfigurationCornerStyleCapsule;
    c.baseBackgroundColor = prominent ? PTTheme.accent : nil;
    c.baseForegroundColor = prominent ? UIColor.whiteColor : PTTheme.accent;
    c.contentInsets = _large ? NSDirectionalEdgeInsetsMake(10, 22, 10, 22) : NSDirectionalEdgeInsetsMake(6, 14, 6, 14);
    UIFont *font = [PTTheme font:_large ? UIFontTextStyleHeadline : UIFontTextStyleSubheadline weight:UIFontWeightSemibold];
    c.attributedTitle = [[NSAttributedString alloc] initWithString:title attributes:@{NSFontAttributeName: font}];
    self.configuration = c;
    self.accessibilityLabel = title;
}

- (void)showState:(PTInstallState)state {
    switch (state) {
        case PTInstallUnknown: [self showTitle:@"Installieren" prominent:NO]; break;
        case PTInstallBehind: [self showTitle:@"Aktualisieren" prominent:YES]; break;
        case PTInstallCurrent: {
            [self showTitle:@"Aktuell" prominent:NO];
            UIButtonConfiguration *c = self.configuration;
            c.baseForegroundColor = UIColor.secondaryLabelColor;
            self.configuration = c;
            self.accessibilityHint = @"Installiert diese Version erneut.";
            return;
        }
    }
    self.accessibilityHint = nil;
}

@end
